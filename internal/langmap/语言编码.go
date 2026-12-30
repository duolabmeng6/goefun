// Package langmap 为翻译服务提供语言代码对照表和区域标识转换。
package langmap

import (
	"maps"
	"sync"

	"github.com/duolabmeng6/goefun/v2/translate"
)

// Pair 按服务的语言代码表依次转换源语言和目标语言的区域标识。
// 匹配到的空编码有效，未匹配时保留原标识。
func Pair(from, to string, codes map[string]string) (string, string) {
	list := translate.New语言列表()
	return list.E从区域标识取接口标识(from, codes), list.E从区域标识取接口标识(to, codes)
}

// Codes 返回一份独立的英文语言名称与接口代码映射，auto 指定该服务的自动检测值。
func Codes(auto string) map[string]string {
	codes := maps.Clone(common())
	codes["Auto"] = auto
	return codes
}

// BaiduCodes 返回独立的百度翻译语言表。相同语言的编码可能与其他服务不同。
func BaiduCodes() map[string]string { return maps.Clone(baidu()) }

// VolcengineCodes 返回独立的火山翻译语言表，保留服务的大小写和地区编码。
func VolcengineCodes() map[string]string { return maps.Clone(volcengine()) }

// 百度和火山收录相同的语言，按列核对各自的编码。
// 通用列为空表示未收录，Auto 的通用值由调用方决定。
type row struct{ name, common, baidu, volcengine string }

var shared = [...]row{
	{"Auto", "", "auto", "auto"},
	{"Simplified Chinese", "zh", "zh", "zh"},
	{"Classical Chinese", "", "wyw", "lzh"},
	{"Traditional Chinese", "zh-tw", "cht", "zh-Hant"},
	{"English", "en", "en", "en"},
	{"Japanese", "ja", "jp", "ja"},
	{"Korean", "ko", "kor", "ko"},
	{"French", "fr", "fra", "fr"},
	{"Spanish", "es", "spa", "es"},
	{"Portuguese", "pt", "pt", "pt"},
	{"Italian", "it", "it", "it"},
	{"German", "de", "de", "de"},
	{"Russian", "ru", "ru", "ru"},
	{"Arabic", "ar", "ara", "ar"},
	{"Swedish", "sv", "swe", "sv"},
	{"Romanian", "ro", "rom", "ro"},
	{"Thai", "th", "th", "th"},
	{"Slovak", "sk", "slo", "sk"},
	{"Dutch", "nl", "nl", "nl"},
	{"Hungarian", "hu", "hu", "hu"},
	{"Greek", "", "el", "el"},
	{"Danish", "da", "dan", "da"},
	{"Finnish", "fi", "fin", "fi"},
	{"Polish", "pl", "pl", "pl"},
	{"Czech", "cs", "cs", "cs"},
	{"Turkish", "tr", "tr", "tr"},
	{"Lithuanian", "lt", "lit", "lt"},
	{"Latvian", "lv", "lav", "lv"},
	{"Ukrainian", "", "ukr", "uk"},
	{"Bulgarian", "bg", "bul", "bg"},
	{"Indonesian", "", "id", "id"},
	{"Malay", "ms", "msa", "ms"},
	{"Slovenian", "sl", "slv", "sl"},
	{"Estonian", "et", "est", "et"},
	{"Vietnamese", "vi", "vie", "vi"},
	{"Persian", "fa", "per", "fa"},
	{"Hindi", "hi", "hin", "hi"},
	{"Telugu", "te", "tel", "te"},
	{"Tamil", "ta", "tam", "ta"},
	{"Urdu", "ur", "urd", "ur"},
	{"Filipino", "fil", "fil", "tl"},
	{"Khmer", "km", "khm", "km"},
	{"Lao", "lo", "lo", "lo"},
	{"Bengali", "bn", "ben", "bn"},
	{"Burmese", "my", "bur", "my"},
	{"Norwegian", "no", "nor", "no"},
	{"Serbian", "", "srp", "sr"},
	{"Croatian", "", "hrv", "hr"},
	{"Mongolian", "mn", "mon", "mn"},
	{"Hebrew", "he", "heb", "iw"},
}

// vendor 延迟生成指定服务的只读模板，仅在首次使用这个服务时分配。
func vendor(selectCode func(row) string) func() map[string]string {
	return sync.OnceValue(func() map[string]string {
		codes := make(map[string]string, len(shared))
		for _, r := range shared {
			codes[r.name] = selectCode(r)
		}
		return codes
	})
}

var baidu = vendor(func(r row) string { return r.baidu })
var volcengine = vendor(func(r row) string { return r.volcengine })
var common = sync.OnceValue(func() map[string]string {
	codes := map[string]string{
		"Auto":                     "",
		"Abkhazian":                "ab",
		"Albanian":                 "sq",
		"Akan":                     "ak",
		"Aragonese":                "an",
		"Amharic":                  "am",
		"Assamese":                 "as",
		"Azerbaijani":              "az",
		"Asturian":                 "ast",
		"Central Huasteca Nahuatl": "nch",
		"Ewe":                      "ee",
		"Aymara":                   "ay",
		"Irish":                    "ga",
		"Ojibwa":                   "oj",
		"Occitan":                  "oc",
		"Oriya":                    "or",
		"Oromo":                    "om",
		"Ossetian":                 "os",
		"Tok Pisin":                "tpi",
		"Bashkir":                  "ba",
		"Basque":                   "eu",
		"Belarusian":               "be",
		"Berber languages":         "ber",
		"Bambara":                  "bm",
		"Pangasinan":               "pag",
		"Northern Sami":            "se",
		"Bemba (Zambia)":           "bem",
		"Blin":                     "byn",
		"Bislama":                  "bi",
		"Baluchi":                  "bal",
		"Icelandic":                "is",
		"Bosnian":                  "bs",
		"Bhojpuri":                 "bho",
		"Breton":                   "br",
		"Chamorro":                 "ch",
		"Chavacano":                "cbk",
		"Chuvash":                  "cv",
		"Tsonga":                   "ts",
		"Tatar":                    "tt",
		"Shan":                     "shn",
		"Tetum":                    "tet",
		"Low German":               "nds",
		"Scots":                    "sco",
		"Dhivehi":                  "dv",
		"Kam":                      "kdx",
		"Kadazan Dusun":            "dtp",
		"Faroese":                  "fo",
		"Sanskrit":                 "sa",
		"Fijian":                   "fj",
		"Friulian":                 "fur",
		"Fur":                      "fvr",
		"Kongo":                    "kg",
		"Guerrero Nahuatl":         "ngu",
		"Kalaallisut":              "kl",
		"Georgian":                 "ka",
		"Gronings":                 "gos",
		"Gujarati":                 "gu",
		"Guarani":                  "gn",
		"Kazakh":                   "kk",
		"Haitian":                  "ht",
		"Hausa":                    "ha",
		"Montenegrin":              "cnr",
		"Hupa":                     "hup",
		"Gilbertese":               "gil",
		"Rundi":                    "rn",
		"K'iche'":                  "quc",
		"Kirghiz":                  "ky",
		"Galician":                 "gl",
		"Catalan":                  "ca",
		"Kabyle":                   "kab",
		"Kannada":                  "kn",
		"Kanuri":                   "kr",
		"Kashubian":                "csb",
		"Khasi":                    "kha",
		"Cornish":                  "kw",
		"Xhosa":                    "xh",
		"Corsican":                 "co",
		"Creek":                    "mus",
		"Crimean Tatar":            "crh",
		"Klingon":                  "tlh",
		"Serbo-Croatian":           "hbs",
		"Quechua":                  "qu",
		"Kashmiri":                 "ks",
		"Kurdish":                  "ku",
		"Latin":                    "la",
		"Latgalian":                "ltg",
		"Limburgish":               "li",
		"Lingala":                  "ln",
		"Ganda":                    "lg",
		"Letzeburgesch":            "lb",
		"Rusyn":                    "rue",
		"Kinyarwanda":              "rw",
		"Romansh":                  "rm",
		"Romany":                   "rom",
		"Lojban":                   "jbo",
		"Malagasy":                 "mg",
		"Manx":                     "gv",
		"Maltese":                  "mt",
		"Marathi":                  "mr",
		"Malayalam":                "ml",
		"Mari (Russia)":            "chm",
		"Macedonian":               "mk",
		"Marshallese":              "mh",
		"Kekchí":                   "kek",
		"Maithili":                 "mai",
		"Morisyen":                 "mfe",
		"Maori":                    "mi",
		"Hmong":                    "hmn",
		"Umbundu":                  "umb",
		"Navajo":                   "nv",
		"Afrikaans":                "af",
		"Nepali":                   "ne",
		"Niuean":                   "niu",
		"Pam":                      "pmn",
		"Papiamento":               "pap",
		"Panjabi":                  "pa",
		"Pushto":                   "ps",
		"Nyanja":                   "ny",
		"Twi":                      "tw",
		"Cherokee":                 "chr",
		"Samoan":                   "sm",
		"Sango":                    "sg",
		"Sinhala":                  "si",
		"Upper Sorbian":            "hsb",
		"Esperanto":                "eo",
		"Swahili":                  "sw",
		"Somali":                   "so",
		"Tagalog":                  "tl",
		"Tajik":                    "tg",
		"Tahitian":                 "ty",
		"Tonga (Tonga Islands)":    "to",
		"Tonga (Zambia)":           "toi",
		"Tigrinya":                 "ti",
		"Tuvalu":                   "tvl",
		"Tuvinian":                 "tyv",
		"Turkmen":                  "tk",
		"Walloon":                  "wa",
		"Waray (Philippines)":      "war",
		"Welsh":                    "cy",
		"Venda":                    "ve",
		"Volapük":                  "vo",
		"Wolof":                    "wo",
		"Udmurt":                   "udm",
		"Uzbek":                    "uz",
		"Interlingue":              "ie",
		"Western Frisian":          "fy",
		"Silesian":                 "szl",
		"Hiligaynon":               "hil",
		"Hawaiian":                 "haw",
		"Modern Greek":             "el",
		"Lingua Franca Nova":       "lfn",
		"Sindhi":                   "sd",
		"Shona":                    "sn",
		"Cebuano":                  "ceb",
		"Syriac":                   "syr",
		"Sundanese":                "su",
		"Armenian":                 "hy",
		"Achinese":                 "ace",
		"Iban":                     "iba",
		"Igbo":                     "ig",
		"Ido":                      "io",
		"Iloko":                    "ilo",
		"Inuktitut":                "iu",
		"Yiddish":                  "yi",
		"Interlingua":              "ia",
		"Indonesia":                "id",
		"Ingush":                   "inh",
		"Yoruba":                   "yo",
		"Zaza":                     "zza",
		"Javanese":                 "jv",
		"Chinese":                  "zh",
		"Cantonese":                "yue",
		"Zulu":                     "zu",
	}

	for _, r := range shared {
		if r.common != "" {
			codes[r.name] = r.common
		}
	}
	return codes
})
