package web

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"lilmail/i18n"
)

const langCookie = "lang"

func I18nMiddleware(supported []string, defaultLang string, secure bool) fiber.Handler {
	sup := normalizeSupported(supported)
	def := defaultLang
	if n, ok := i18n.NormalizeWithSupported(def, sup); ok {
		def = n
	} else {
		def = i18n.DefaultLang
		if !contains(sup, def) && len(sup) > 0 {
			def = sup[0]
		}
	}

	return func(c *fiber.Ctx) error {
		lang := def

		if raw := c.Query("lang"); raw != "" {
			if q, ok := i18n.NormalizeWithSupported(raw, sup); ok {
				lang = q
			} else {
				lang = def
			}
		} else if ck, ok := i18n.NormalizeWithSupported(c.Cookies(langCookie), sup); ok {
			lang = ck
		} else if h := c.Get("Accept-Language"); h != "" {
			if al := i18n.FromAcceptLanguage(h, sup); contains(sup, al) {
				lang = al
			}
		}

		if q, ok := i18n.NormalizeWithSupported(c.Query("lang"), sup); ok {
			c.Cookie(&fiber.Cookie{
				Name:     langCookie,
				Value:    q,
				Path:     "/",
				SameSite: "Lax",
				Secure:   secure,
				HTTPOnly: true,
			})
		}

		c.Locals("lang", lang)
		return c.Next()
	}
}

func normalizeSupported(supported []string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(l string) {
		if n, ok := i18n.Normalize(l); ok && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	add(i18n.SourceLang)
	for _, s := range supported {
		add(s)
	}
	if len(out) == 0 {
		out = []string{i18n.SourceLang}
	}
	return out
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}
