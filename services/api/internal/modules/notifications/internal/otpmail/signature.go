package otpmail

import (
	_ "embed"
	"fmt"
)

// Imagens da marca, copiadas de docs/Bora-marca-implementacao/assets.
var (
	// iconPNG tem 144 px, para aparecer com 72.
	//go:embed assets/email-icone-144.png
	iconPNG []byte
	// logoPNG tem 84 px de altura, para aparecer com 28.
	//go:embed assets/bora-logo-cor-84.png
	logoPNG []byte
)

// signature é a assinatura da marca (aplicacoes/assinatura-email.html). O cargo, o e-mail e o site
// do modelo ficam de fora: quem assina é a equipe, e o Bora ainda não tem site nem e-mail de contato.
func signature(t texts) string {
	return fmt.Sprintf(`<table cellpadding="0" cellspacing="0" border="0" role="presentation" style="border-collapse:collapse;font-family:'Plus Jakarta Sans',Arial,Helvetica,sans-serif">
<tr>
<td style="padding:0 20px 0 0;vertical-align:middle"><img src="cid:bora-icone" width="72" height="72" alt="Bora" style="display:block;border:0;width:72px;height:72px"></td>
<td style="padding:0 0 0 20px;border-left:2px solid #E7ECEB;vertical-align:middle">
<div style="font-size:18px;line-height:24px;font-weight:800;color:#15201F">%s</div>
<div style="padding-top:6px;font-size:13px;line-height:18px;color:#5E6B69">%s</div>
</td>
</tr>
</table>`, t.team, t.tagline)
}
