// Package mail envia e-mail por SMTP. Em desenvolvimento, o servidor é o MailHog.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"slices"
	"strings"
	"time"
)

const sendTimeout = 15 * time.Second

// Message é um e-mail com versão em texto e em HTML.
type Message struct {
	To, Subject, Text, HTML string
	// Images são as imagens embutidas do HTML, citadas como <img src="cid:ID">.
	Images []Image
}

// Image é um PNG embutido na mensagem. ID usa só letras, números, ponto e hífen.
type Image struct {
	ID  string
	PNG []byte
}

// SMTP envia por um servidor SMTP, com STARTTLS quando ele oferece.
type SMTP struct {
	Addr, From, Username, Password string
}

// Send entrega a mensagem ao servidor.
func (s SMTP) Send(ctx context.Context, m Message) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("SMTP_FROM inválido: %w", err)
	}
	if strings.ContainsAny(m.To+m.Subject, "\r\n") {
		return errors.New("quebra de linha no cabeçalho do e-mail")
	}
	body, err := build(from, m)
	if err != nil {
		return err
	}
	host, _, err := net.SplitHostPort(s.Addr)
	if err != nil {
		return fmt.Errorf("SMTP_ADDR inválido: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = c.Close() }()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.Username != "" {
		// PlainAuth se recusa a mandar a senha sem TLS (exceto em localhost).
		if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return err
		}
	}
	if err := c.Mail(from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(m.To); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// build monta multipart/alternative: o texto e, ao lado, o HTML. Com imagens, o HTML vai num
// multipart/related junto com elas, para abrirem sem depender de um endereço na internet.
func build(from *mail.Address, m Message) ([]byte, error) {
	var b bytes.Buffer
	alt := multipart.NewWriter(&b)
	for _, h := range [][2]string{
		{"From", from.String()},
		{"To", m.To},
		{"Subject", mime.QEncoding.Encode("utf-8", m.Subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"MIME-Version", "1.0"},
		{"Content-Type", "multipart/alternative; boundary=" + alt.Boundary()},
	} {
		fmt.Fprintf(&b, "%s: %s\r\n", h[0], h[1])
	}
	b.WriteString("\r\n")
	if err := writeText(alt, "text/plain", m.Text); err != nil {
		return nil, err
	}
	if len(m.Images) == 0 {
		if err := writeText(alt, "text/html", m.HTML); err != nil {
			return nil, err
		}
	} else if err := writeRelated(alt, m); err != nil {
		return nil, err
	}
	err := alt.Close()
	return b.Bytes(), err
}

func writeText(mp *multipart.Writer, contentType, body string) error {
	w, err := mp.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType + "; charset=utf-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	qp := quotedprintable.NewWriter(w)
	if _, err := qp.Write([]byte(body)); err != nil {
		return err
	}
	return qp.Close()
}

func writeRelated(alt *multipart.Writer, m Message) error {
	var b bytes.Buffer
	rel := multipart.NewWriter(&b)
	if err := writeText(rel, "text/html", m.HTML); err != nil {
		return err
	}
	for _, img := range m.Images {
		w, err := rel.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {"image/png"},
			"Content-Transfer-Encoding": {"base64"},
			"Content-ID":                {"<" + img.ID + ">"},
			"Content-Disposition":       {`inline; filename="` + img.ID + `.png"`},
		})
		if err != nil {
			return err
		}
		// Linhas de até 76 caracteres, como pede a RFC 2045.
		for line := range slices.Chunk(img.PNG, 57) {
			if _, err := fmt.Fprintf(w, "%s\r\n", base64.StdEncoding.EncodeToString(line)); err != nil {
				return err
			}
		}
	}
	if err := rel.Close(); err != nil {
		return err
	}
	w, err := alt.CreatePart(textproto.MIMEHeader{
		"Content-Type": {`multipart/related; type="text/html"; boundary=` + rel.Boundary()},
	})
	if err != nil {
		return err
	}
	_, err = w.Write(b.Bytes())
	return err
}
