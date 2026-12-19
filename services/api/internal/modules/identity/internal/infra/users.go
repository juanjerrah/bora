// Package infra liga o módulo ao PostgreSQL, ao Redis e aos provedores de login.
package infra

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/identity/internal/app"
	"bora/services/api/internal/modules/identity/internal/domain"
	"bora/services/api/internal/platform/outbox"
)

// Eventos publicados. Contratos em packages/events/schemas/identity.
const (
	eventOTPRequested     = "identity.otp_requested.v1"
	eventUserRegistered   = "identity.user_registered.v1"
	eventAnonymousMerged  = "identity.anonymous_merged.v1"
	eventInterestsChanged = "identity.interests_changed.v1"
)

const userColumns = `id::text, anonymous, name, coalesce(email, ''), interests, created_at`

// Users implementa app.Users no schema identity.
type Users struct {
	DB     *pgxpool.Pool
	Module string // schema do outbox
}

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Anonymous, &u.Name, &u.Email, &u.Interests, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, app.ErrUserNotFound
	}
	return u, err
}

// CreateAnonymous cria uma conta sem identidade.
func (r *Users) CreateAnonymous(ctx context.Context) (domain.User, error) {
	return scanUser(r.DB.QueryRow(ctx, `INSERT INTO identity.users (anonymous) VALUES (true) RETURNING `+userColumns))
}

// ByID busca a conta.
func (r *Users) ByID(ctx context.Context, id string) (domain.User, error) {
	return scanUser(r.DB.QueryRow(ctx, `SELECT `+userColumns+` FROM identity.users WHERE id = $1`, id))
}

// PublishOTP pede o envio do código. O código vai em "secret", que o relay apaga depois de publicar.
func (r *Users) PublishOTP(ctx context.Context, email, code, locale string, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		return outbox.Write(ctx, tx, r.Module, eventOTPRequested, map[string]any{
			"email":          email,
			"locale":         locale,
			"expires_at":     expiresAt.UTC(),
			outbox.SecretKey: map[string]string{"code": code},
		})
	})
}

// UpdateProfile grava os campos informados.
func (r *Users) UpdateProfile(ctx context.Context, id string, name *string, interests []string) (domain.User, error) {
	var u domain.User
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		var err error
		u, err = scanUser(tx.QueryRow(ctx, `UPDATE identity.users
			SET name = coalesce($2, name), interests = coalesce($3, interests), updated_at = now()
			WHERE id = $1 RETURNING `+userColumns, id, name, interests))
		if err != nil || interests == nil {
			return err
		}
		return outbox.Write(ctx, tx, r.Module, eventInterestsChanged, map[string]any{"user_id": u.ID, "interests": u.Interests})
	})
	return u, err
}

// SignIn encontra ou cria a conta da identidade. Dois logins simultâneos da mesma pessoa
// batem no índice único; quem perde tenta de novo e encontra a conta pronta.
func (r *Users) SignIn(ctx context.Context, id domain.ExternalIdentity, anonymousID string) (domain.User, error) {
	var u domain.User
	var err error
	for range 3 {
		err = pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
			var err error
			u, err = r.signIn(ctx, tx, id, anonymousID)
			return err
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			break
		}
	}
	return u, err
}

func (r *Users) signIn(ctx context.Context, tx pgx.Tx, id domain.ExternalIdentity, anonymousID string) (domain.User, error) {
	anon, err := r.lockAnonymous(ctx, tx, anonymousID)
	if err != nil {
		return domain.User{}, err
	}
	// A identidade exata ganha; depois, a conta com o mesmo e-mail. Ligar pelo e-mail é
	// seguro porque toda conta com e-mail já o provou, por código ou pelo provedor.
	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM identity.users
		WHERE id = (SELECT user_id FROM identity.auth_identities WHERE provider = $1 AND subject = $2)`, id.Provider, id.Subject))
	if errors.Is(err, app.ErrUserNotFound) && id.Email != "" {
		u, err = scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM identity.users WHERE email = $1`, id.Email))
	}
	switch {
	case errors.Is(err, app.ErrUserNotFound):
		if u, err = r.register(ctx, tx, id, anon); err != nil {
			return domain.User{}, err
		}
	case err != nil:
		return domain.User{}, err
	case anon != nil:
		if u, err = r.merge(ctx, tx, *anon, u); err != nil {
			return domain.User{}, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO identity.auth_identities (provider, subject, user_id) VALUES ($1, $2, $3)
		ON CONFLICT (provider, subject) DO NOTHING`, id.Provider, id.Subject, u.ID)
	return u, err
}

// lockAnonymous devolve nil se não houver conta anônima para unir.
func (r *Users) lockAnonymous(ctx context.Context, tx pgx.Tx, id string) (*domain.User, error) {
	if id == "" {
		return nil, nil
	}
	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM identity.users WHERE id = $1 AND anonymous FOR UPDATE`, id))
	if errors.Is(err, app.ErrUserNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// register cria a conta. Se havia uma anônima, ela mesma vira a conta: o id não muda
// e nada do que a pessoa escolheu precisa ser movido.
func (r *Users) register(ctx context.Context, tx pgx.Tx, id domain.ExternalIdentity, anon *domain.User) (domain.User, error) {
	var email *string
	if id.Email != "" {
		email = &id.Email
	}
	var row pgx.Row
	if anon != nil {
		row = tx.QueryRow(ctx, `UPDATE identity.users
			SET anonymous = false, email = $2, name = $3, terms_accepted_at = now(), updated_at = now()
			WHERE id = $1 RETURNING `+userColumns, anon.ID, email, id.Name)
	} else {
		row = tx.QueryRow(ctx, `INSERT INTO identity.users (anonymous, email, name, terms_accepted_at)
			VALUES (false, $1, $2, now()) RETURNING `+userColumns, email, id.Name)
	}
	u, err := scanUser(row)
	if err != nil {
		return domain.User{}, err
	}
	return u, outbox.Write(ctx, tx, r.Module, eventUserRegistered, map[string]any{"user_id": u.ID, "provider": id.Provider})
}

// merge une a anônima a uma conta que já existia. Os outros módulos movem os próprios
// dados ao receber o evento.
func (r *Users) merge(ctx context.Context, tx pgx.Tx, anon, into domain.User) (domain.User, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM identity.users WHERE id = $1`, anon.ID); err != nil {
		return domain.User{}, err
	}
	return into, outbox.Write(ctx, tx, r.Module, eventAnonymousMerged, map[string]any{"from_user_id": anon.ID, "to_user_id": into.ID})
}
