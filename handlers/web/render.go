package web

import (
	"github.com/gofiber/fiber/v2"

	"lilmail/i18n"
)

func Render(c *fiber.Ctx, name string, data fiber.Map, layout ...string) error {
	lang := Lang(c)
	if data == nil {
		data = fiber.Map{}
	}
	data["T"] = i18n.For(lang)
	data["Lang"] = lang
	data["I18nJSON"] = i18n.JSJSON(lang)
	return c.Render(name, data, layout...)
}

func Lang(c *fiber.Ctx) string {
	if l, ok := c.Locals("lang").(string); ok && l != "" {
		return l
	}
	return i18n.DefaultLang
}

func T(c *fiber.Ctx, key string, args ...interface{}) string {
	return i18n.For(Lang(c)).T(key, args...)
}
