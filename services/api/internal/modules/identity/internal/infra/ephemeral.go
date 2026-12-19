package infra

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"bora/services/api/internal/modules/identity/internal/app"
)

// Ephemeral implementa app.Ephemeral no Redis. Cada operação que lê e decide é um
// script Lua, para continuar correta com chamadas simultâneas.
type Ephemeral struct{ Redis *redis.Client }

// Conta o uso e abre a janela no primeiro. Devolve {contagem, ms restantes}.
var hitScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
  ttl = tonumber(ARGV[1])
end
return {n, ttl}`)

// Hit conta um uso da chave na janela.
func (e *Ephemeral) Hit(ctx context.Context, key string, limit int, window time.Duration) error {
	res, err := hitScript.Run(ctx, e.Redis, []string{"rl:" + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return err
	}
	if res[0] > int64(limit) {
		return app.RateLimitError{RetryAfter: time.Duration(res[1]) * time.Millisecond}
	}
	return nil
}

// SaveOTP troca o código do e-mail; o anterior deixa de valer.
func (e *Ephemeral) SaveOTP(ctx context.Context, email, hash string, ttl time.Duration) error {
	key := "otp:" + email
	_, err := e.Redis.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, key, "hash", hash, "attempts", 0)
		p.PExpire(ctx, key, ttl)
		return nil
	})
	return err
}

// Gasta a tentativa antes de comparar. Acerto ou última tentativa apagam o código.
var checkOTPScript = redis.NewScript(`
local hash = redis.call('HGET', KEYS[1], 'hash')
if not hash then return 'expired' end
local n = redis.call('HINCRBY', KEYS[1], 'attempts', 1)
if hash == ARGV[1] then
  redis.call('DEL', KEYS[1])
  return 'ok'
end
if n >= tonumber(ARGV[2]) then
  redis.call('DEL', KEYS[1])
  return 'expired'
end
return 'wrong'`)

// CheckOTP confere o código.
func (e *Ephemeral) CheckOTP(ctx context.Context, email, hash string, maxAttempts int) error {
	res, err := checkOTPScript.Run(ctx, e.Redis, []string{"otp:" + email}, hash, maxAttempts).Text()
	if err != nil {
		return err
	}
	switch res {
	case "ok":
		return nil
	case "wrong":
		return app.ErrOTPWrong
	default:
		return app.ErrOTPExpired
	}
}

func sessionKey(id string) string { return "refresh:" + id }

// CreateSession abre uma sessão de refresh.
func (e *Ephemeral) CreateSession(ctx context.Context, id, hash string, s app.Session, ttl time.Duration) error {
	_, err := e.Redis.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, sessionKey(id), "user", s.UserID, "anon", s.Anonymous, "cur", hash)
		p.PExpire(ctx, sessionKey(id), ttl)
		return nil
	})
	return err
}

// cur é o token válido; prev, o que ele substituiu em "rot". Reusar prev dentro da
// tolerância gera outro token sem estender a janela; fora dela, apaga a sessão.
var rotateScript = redis.NewScript(`
local s = redis.call('HMGET', KEYS[1], 'user', 'anon', 'cur', 'prev', 'rot')
if not s[1] then return {'missing'} end
local now = tonumber(ARGV[3])
if s[3] == ARGV[1] then
  redis.call('HSET', KEYS[1], 'cur', ARGV[2], 'prev', ARGV[1], 'rot', now)
elseif s[4] == ARGV[1] and now - tonumber(s[5]) <= tonumber(ARGV[4]) then
  redis.call('HSET', KEYS[1], 'cur', ARGV[2])
else
  redis.call('DEL', KEYS[1])
  return {'reused'}
end
redis.call('PEXPIRE', KEYS[1], ARGV[5])
return {'ok', s[1], s[2]}`)

// RotateSession troca o token da sessão.
func (e *Ephemeral) RotateSession(ctx context.Context, id, oldHash, newHash string, grace, ttl time.Duration) (app.Session, error) {
	res, err := rotateScript.Run(ctx, e.Redis, []string{sessionKey(id)},
		oldHash, newHash, time.Now().UnixMilli(), grace.Milliseconds(), ttl.Milliseconds()).StringSlice()
	if err != nil {
		return app.Session{}, err
	}
	if len(res) != 3 || res[0] != "ok" {
		return app.Session{}, app.ErrSession
	}
	return app.Session{UserID: res[1], Anonymous: res[2] == "1"}, nil
}

// DeleteSession encerra a sessão de quem apresentar o token dela.
func (e *Ephemeral) DeleteSession(ctx context.Context, id, hash string) error {
	cur, err := e.Redis.HMGet(ctx, sessionKey(id), "cur", "prev").Result()
	if err != nil {
		return fmt.Errorf("ler sessão: %w", err)
	}
	for _, v := range cur {
		if v == hash {
			return e.RevokeSession(ctx, id)
		}
	}
	return nil
}

// RevokeSession apaga a sessão.
func (e *Ephemeral) RevokeSession(ctx context.Context, id string) error {
	if err := e.Redis.Del(ctx, sessionKey(id)).Err(); err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	return nil
}
