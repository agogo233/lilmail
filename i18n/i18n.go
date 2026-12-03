package i18n

import (
	"embed"
	"encoding/json"
	"html/template"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed en.json zh-CN.json
var files embed.FS

const (
	DefaultLang = "en"
	SourceLang  = "en"
	ZhCN        = "zh-CN"
)

var supportedLangs = []string{SourceLang, ZhCN}

func Supported() []string {
	out := make([]string, len(supportedLangs))
	copy(out, supportedLangs)
	return out
}

func IsSupported(lang string) bool {
	_, ok := Normalize(lang)
	return ok
}

func Normalize(lang string) (string, bool) {
	l := strings.ToLower(strings.TrimSpace(lang))
	if l == "" {
		return "", false
	}
	l = strings.ReplaceAll(l, "_", "-")
	if l == "*" {
		return DefaultLang, true
	}
	switch l {
	case "zh", "zh-hans", "zh-cn", "zh-sg", "zh-my":
		return ZhCN, true
	case "zh-tw", "zh-hant", "zh-hk", "zh-mo":
		return "", false
	}
	for _, s := range supportedLangs {
		if strings.EqualFold(s, l) {
			return s, true
		}
	}
	if strings.HasPrefix(l, "en-") {
		return SourceLang, true
	}
	if strings.HasPrefix(l, "zh-cn-") {
		return ZhCN, true
	}
	return "", false
}

func NormalizeWithSupported(lang string, sup []string) (string, bool) {
	norm, ok := Normalize(lang)
	if !ok {
		return "", false
	}
	for _, s := range sup {
		if strings.EqualFold(s, norm) {
			return norm, true
		}
	}
	return "", false
}

type Translator struct {
	lang     string
	dict     map[string]string
	fallback map[string]string
}

func (t Translator) Lang() string {
	if t.lang == "" {
		return DefaultLang
	}
	return t.lang
}

func (t Translator) IsChinese() bool { return t.Lang() == ZhCN }

func (t Translator) T(key string, args ...interface{}) string {
	v, ok := t.dict[key]
	if !ok {
		if f, ok2 := t.fallback[key]; ok2 {
			v = f
		} else {
			v = key
		}
	}
	if v == "" {
		return v
	}
	if len(args) >= 1 && args[0] != nil {
		v = strings.ReplaceAll(v, "{{.}}", argString(args[0]))
	}
	return v
}

func argString(a interface{}) string {
	switch x := a.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		s := string(b)
		if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
			return s[1 : len(s)-1]
		}
		return s
	}
}

var (
	once     sync.Once
	catalogs map[string]map[string]string
)

func load() {
	once.Do(func() {
		catalogs = make(map[string]map[string]string)
		names := []string{SourceLang, ZhCN}
		for _, name := range names {
			data, err := files.ReadFile(name + ".json")
			if err != nil {
				continue
			}
			m := make(map[string]string)
			if err := json.Unmarshal(data, &m); err != nil {
				continue
			}
			catalogs[name] = m
		}
		if _, ok := catalogs[SourceLang]; !ok {
			catalogs[SourceLang] = map[string]string{}
		}
	})
}

func For(lang string) Translator {
	load()
	norm, ok := Normalize(lang)
	if !ok {
		norm = DefaultLang
	}
	dict := catalogs[norm]
	if dict == nil {
		dict = catalogs[DefaultLang]
		norm = DefaultLang
	}
	fb := catalogs[DefaultLang]
	return Translator{lang: norm, dict: dict, fallback: fb}
}

func T(lang, key string, args ...interface{}) string { return For(lang).T(key, args...) }

func (t Translator) JSJSON() template.JS { return JSJSON(t.Lang()) }

func JSJSON(lang string) template.JS {
	tr := For(lang)
	merged := make(map[string]string, len(tr.fallback)+len(tr.dict))
	for k, v := range tr.fallback {
		merged[k] = v
	}
	for k, v := range tr.dict {
		merged[k] = v
	}
	b, err := json.Marshal(merged)
	if err != nil {
		return template.JS("{}")
	}
	s := strings.ReplaceAll(string(b), "</", "<\\/")
	return template.JS(s)
}

var zhMonths = []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
var enMonthsLong = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var enMonthsShort = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

var zhWeekLong = []string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
var zhWeekShort = []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
var enWeekLong = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
var enWeekShort = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

func MonthName(lang string, m time.Month) string {
	i := int(m) - 1
	if i < 0 || i > 11 {
		return m.String()
	}
	if For(lang).IsChinese() {
		return zhMonths[i]
	}
	return enMonthsLong[i]
}

func MonthShort(lang string, m time.Month) string {
	i := int(m) - 1
	if i < 0 || i > 11 {
		return m.String()
	}
	if For(lang).IsChinese() {
		return zhMonths[i]
	}
	return enMonthsShort[i]
}

func WeekdayLong(lang string, w time.Weekday) string {
	i := int(w)
	if i < 0 || i > 6 {
		return w.String()
	}
	if For(lang).IsChinese() {
		return zhWeekLong[i]
	}
	return enWeekLong[i]
}

func WeekdayShort(lang string, w time.Weekday) string {
	i := int(w)
	if i < 0 || i > 6 {
		return w.String()
	}
	if For(lang).IsChinese() {
		return zhWeekShort[i]
	}
	return enWeekShort[i]
}

func FormatDateOnly(lang string, tm time.Time) string {
	if tm.IsZero() {
		return ""
	}
	if For(lang).IsChinese() {
		return formatZhDate(tm.In(time.Local))
	}
	return tm.Format("Jan 02, 2006")
}

func formatZhDate(t time.Time) string {
	return t.Format("2006年") + strconv.Itoa(int(t.Month())) + "月" + strconv.Itoa(t.Day()) + "日"
}

func FormatDate(lang string, tm time.Time) string {
	if tm.IsZero() {
		return ""
	}
	tr := For(lang)

	if tr.IsChinese() {
		now := time.Now().In(time.Local)
		d := tm.In(time.Local)
		key := ""
		switch {
		case sameDay(d, now):
			key = "today"
		case sameDay(d, now.AddDate(0, 0, -1)):
			key = "yesterday"
		case sameDay(d, now.AddDate(0, 0, -2)):
			key = "day_before_yesterday"
		}
		if key != "" {
			return tr.T(key) + " " + d.Format("15:04")
		}
		return formatZhDate(d) + " " + d.Format("15:04")
	}

	return tm.Format("Jan 02, 2006 15:04")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func FromAcceptLanguage(header string, sup []string) string {
	if sup == nil || len(sup) == 0 {
		sup = supportedLangs
	}
	type pref struct {
		lang string
		q    float64
		ord  int
	}
	var prefs []pref
	parts := strings.Split(header, ",")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		lang := p
		q := 1.0
		if idx := strings.Index(p, ";"); idx >= 0 {
			lang = strings.TrimSpace(p[:idx])
			rest := p[idx+1:]
			for _, kv := range strings.Split(rest, ";") {
				kv = strings.TrimSpace(kv)
				if strings.HasPrefix(kv, "q=") {
					q = parseQ(strings.TrimPrefix(kv, "q="))
				}
			}
		}
		prefs = append(prefs, pref{lang: lang, q: q, ord: i})
	}
	sort.SliceStable(prefs, func(i, j int) bool {
		if prefs[i].q != prefs[j].q {
			return prefs[i].q > prefs[j].q
		}
		return prefs[i].ord < prefs[j].ord
	})
	for _, pr := range prefs {
		if pr.q <= 0 {
			continue
		}
		if n, ok := NormalizeWithSupported(pr.lang, sup); ok {
			return n
		}
	}
	if _, ok := NormalizeWithSupported(DefaultLang, sup); ok {
		return DefaultLang
	}
	if len(sup) > 0 {
		if n, ok := Normalize(sup[0]); ok {
			return n
		}
		return sup[0]
	}
	return DefaultLang
}

func parseQ(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 1.0
	}
	var v float64
	var frac float64
	var scale float64 = 1
	i := 0
	intPart := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		intPart = intPart*10 + int(s[i]-'0')
		i++
	}
	v = float64(intPart)
	if i < len(s) && s[i] == '.' {
		i++
		scale = 0.1
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			frac += float64(s[i]-'0') * scale
			scale /= 10
			i++
		}
	}
	v += frac
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return v
}
