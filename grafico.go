package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG: posts por blog, determinístico byte a byte.
func GraficoSVG(r Resultado) string {
	var b strings.Builder
	altura := 110 + len(r.Blogs)*58
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="%d" viewBox="0 0 640 %d">`, altura, altura)
	b.WriteString(`<style>.tit{font:700 24px sans-serif;fill:#ecfccb}.sub{font:14px sans-serif;fill:#a3e635}.rot{font:600 16px sans-serif;fill:#ecfccb}.num{font:700 18px sans-serif;fill:#a3e635}</style>`)
	fmt.Fprintf(&b, `<rect width="640" height="%d" rx="24" fill="#171a12"/>`, altura)
	b.WriteString(`<text x="36" y="44" class="tit">ARA 247 · Blogs em Rede</text>`)
	b.WriteString(`<text x="36" y="68" class="sub">Posts por blog da rede</text>`)
	maximo := 1
	for _, blog := range r.Blogs {
		if blog.Posts > maximo {
			maximo = blog.Posts
		}
	}
	y := 96
	for _, blog := range r.Blogs {
		largura := 420 * blog.Posts / maximo
		fmt.Fprintf(&b, `<text x="36" y="%d" class="rot">%s</text>`, y, html.EscapeString(blog.Nome))
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="420" height="18" rx="9" fill="#2a2f1e"/>`, y+10)
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%d" height="18" rx="9" fill="#a3e635"/>`, y+10, largura)
		fmt.Fprintf(&b, `<text x="470" y="%d" class="num">%d</text>`, y+25, blog.Posts)
		y += 58
	}
	b.WriteString("</svg>\n")
	return b.String()
}
