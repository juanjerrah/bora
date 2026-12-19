package mail

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"testing"
)

// parts lê um multipart e devolve o tipo e o corpo de cada parte.
func parts(t *testing.T, contentType string, body io.Reader) (types []string, bodies [][]byte, ids []string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(body, params["boundary"])
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return types, bodies, ids
		}
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(p)
		if err != nil {
			t.Fatal(err)
		}
		types = append(types, p.Header.Get("Content-Type"))
		bodies = append(bodies, b)
		ids = append(ids, p.Header.Get("Content-ID"))
	}
}

func TestBuild(t *testing.T) {
	from := &mail.Address{Name: "Bora", Address: "bora@bora.local"}
	png := bytes.Repeat([]byte{0x89, 'P', 'N', 'G'}, 50)
	m := Message{To: "ana@email.com", Subject: "Olá", Text: "texto", HTML: `<img src="cid:logo">`}

	read := func(m Message) ([]string, [][]byte) {
		raw, err := build(from, m)
		if err != nil {
			t.Fatal(err)
		}
		msg, err := mail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		types, bodies, _ := parts(t, msg.Header.Get("Content-Type"), msg.Body)
		if len(types) != 2 || types[0] != "text/plain; charset=utf-8" || string(bodies[0]) != m.Text {
			t.Fatalf("partes: %v", types)
		}
		return types, bodies
	}

	if types, bodies := read(m); types[1] != "text/html; charset=utf-8" || string(bodies[1]) != m.HTML {
		t.Errorf("sem imagem: %v %s", types, bodies[1])
	}

	m.Images = []Image{{ID: "logo", PNG: png}}
	types, bodies := read(m)
	inner, content, ids := parts(t, types[1], bytes.NewReader(bodies[1]))
	if len(inner) != 2 || string(content[0]) != m.HTML || inner[1] != "image/png" || ids[1] != "<logo>" {
		t.Fatalf("com imagem: %v %v", inner, ids)
	}
	got, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(content[1])))
	if err != nil || !bytes.Equal(got, png) {
		t.Errorf("a imagem chegou diferente: %v", err)
	}
}
