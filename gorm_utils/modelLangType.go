package gorm_utils

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/youthlin/t"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/gormutils/common_type"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/gormutils/interface_type"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/utils/stringsutils"
	"golang.org/x/text/language"
)

// Lang 语言
type Lang string

const (
	DefaultLanguage = LangEnUS // 默认语言
	BackLanguage    = LangZhCN // 后台语言
	SourceLanguage  = LangZhCN // 原始语言

	KeyLanguage          = "Lang"            // 请求头的语言标识
	KeyCtxTranslations   = "$Translations"   // 上下文的ts
	HeaderAcceptLanguage = "Accept-Language" // 浏览器语言
	HeaderKeyLang        = "X-Lang"          // 请求头的语言标识
)

func (e Lang) Value() string {
	return string(e)
}
func (e Lang) Text() string {
	for _, v := range LangList {
		if e == v.Lang || stringsutils.Contains(v.AliasList, e) {
			return v.Name
		}
	}
	return "<未知>"
}
func (e *Lang) MarshalJSON() ([]byte, error) {
	return interface_type.MarshalJSONString(e)
}
func (e *Lang) UnmarshalJSON(data []byte) error {
	if value, err := interface_type.UnmarshalJSONString(data); err != nil {
		return err
	} else {
		*e = Lang(value)
	}
	return nil
}

// InitLang 初始化语言
// sourceLang 源语言  翻译前的语言，做为翻译key的语言，本项目为中文
// path 翻译文件路径
func InitLang(sourceLang Lang, path string) {
	Init()
	if sourceLang == "" {
		sourceLang = SourceLanguage
	}
	if path == "" {
		path = "resource/lang"
	}
	source := string(sourceLang)
	t.SetLocale(source)
	t.Load(path)
	t.SetSourceCodeLocale(source)
}

// SetTs 设置请求关联的翻译
func SetTs(c *gin.Context, lang string) {
	lang = Language2Ts(lang)
	c.Set(KeyCtxTranslations, t.L(lang))
}

// GetTs 获取请求关联的翻译
func GetTs(c *gin.Context, lang string) *t.Translations {
	if c != nil {
		if tr, ok := c.Get(KeyCtxTranslations); ok {
			if tr != nil {
				if ts, ok := tr.(*t.Translations); ok {
					return ts
				}
			}
		}
	}
	lang = Language2Ts(lang)
	ts := t.L(lang)
	if c != nil && ts != nil {
		c.Set(KeyCtxTranslations, ts)
	}
	return ts
}

// FrontMiddleware 前端中间件
func FrontMiddleware(ctx *gin.Context) {
	lang := GetLang(ctx, string(DefaultLanguage))
	SetTs(ctx, lang)
	ctx.Next()
}

// BackMiddleware 后台中间件
func BackMiddleware(ctx *gin.Context) {
	lang := GetLang(ctx, string(BackLanguage))
	SetTs(ctx, lang)
	ctx.Next()
}

func Language2Ts(langStr string) string {
	if langStr == "" {
		return string(DefaultLanguage)
	}
	langStr = strings.ReplaceAll(langStr, "-", "_")
	lang := Lang(langStr)
	for _, v := range LangList {
		if v.Lang == lang || stringsutils.Contains(v.AliasList, lang) {
			return string(v.AliasList[0])
		}
	}
	return string(DefaultLanguage)
}

// GetLang 获取请求头里语言标识
func GetLang(ctx *gin.Context, defLang string) string {
	// 1 Query 中设置了语言
	lang := ctx.Query(KeyLanguage)
	// 2 header 中设置了语言
	if lang == "" {
		lang = ctx.GetHeader(HeaderKeyLang)
	}
	// 3 cookie 中设置了语言
	if lang == "" {
		var err error
		lang, err = ctx.Cookie(KeyLanguage)
		if err != nil {
			lang = ""
		}
	}
	// 4 header 浏览器标头获取语言
	if lang == "" {
		accept := ctx.GetHeader(HeaderAcceptLanguage)
		if accept != "" {
			supported := t.Locales()
			var supportedTags []language.Tag
			for _, lang2 := range supported {
				supportedTags = append(supportedTags, language.Make(lang2))
			}
			matcher := language.NewMatcher(supportedTags)
			userPref, _, err := language.ParseAcceptLanguage(accept)
			if err == nil {
				_, index, _ := matcher.Match(userPref...)
				lang = supported[index]
			}
		}
	}
	// 5 默认语言
	if lang == "" {
		lang = defLang
	}
	return lang
}

type LangAppStruct struct {
	LangStruct
	Lang string `json:"lang"` // 语言通用标识

	Sort      int                                                  `json:"sort,omitempty"`
	AliasList []Lang                                               `json:"alias_list,omitempty"`
	Supports  map[common_type.ServicesTag]common_type.EnableStatus `json:"supports,omitempty"`
}

var LangMaps []Lang

func Init() {
	for _, v := range LangList {
		LangMaps = append(LangMaps, v.Lang)
	}
}

// GetLangMaps 语言列表
func GetLangMaps(tag common_type.ServicesTag) []*LangAppStruct {
	var m []*LangAppStruct
	if tag == "" {
		for _, v := range LangList {
			if len(v.Supports) > 0 {
				for _, isSupport := range v.Supports {
					if isSupport == common_type.Enabled {
						v2 := &LangAppStruct{LangStruct: v, Lang: string(v.Lang)}
						m = append(m, v2)
						break
					}
				}
			}
		}
	} else {
		for _, v := range LangList {
			if len(v.Supports) > 0 {
				if isSupport, ok := v.Supports[tag]; ok && isSupport == common_type.Enabled {
					v2 := &LangAppStruct{LangStruct: v, Lang: string(v.Lang)}
					m = append(m, v2)
				}
			}
		}
	}
	return m
}

type LangStruct struct {
	Lang      Lang   `gorm:"column:lang;type:varchar(64);uniqueIndex:uix_lang;comment:语言标识;" json:"lang"` // 语言通用标识
	AliasList []Lang `gorm:"column:alias_list;type:json;serializer:json;comment:别名列表;" json:"alias_list"` // 别名列表
	Name      string `gorm:"column:name;type:varchar(64);comment:语言名称" json:"name"`                       // 语言名称
	Area      string `gorm:"column:area;type:varchar(64);comment:语言地区" json:"area"`                       // 语言地区
	Sort      int    `gorm:"column:sort;type:int(10);comment:排序" json:"sort"`                             // 排序(大到小)

	Supports map[common_type.ServicesTag]common_type.EnableStatus `gorm:"column:supports;type:json;serializer:json;comment:服务功能支持" json:"supports,omitempty"` // 语言服务支持 {"服务标签 1: APP多语言  101: 后台多语言": "是否启用 1:启用 2:禁用",...}
	Extends  *LangExtends                                         `gorm:"column:extends;type:json;serializer:json;comment:扩展字段" json:"extends,omitempty"`     // 扩展字段
}
type LangExtends struct {
}

// ValidateLang 是否为有效值
func ValidateLang(v Lang) error {
	if LangMaps == nil {
		Init()
	}
	if !stringsutils.Contains(LangMaps, v) {
		return errors.New(t.T("语言值无效"))
	}
	return nil
}

// MultiLangData 语言数据
func MultiLangData(in map[string]string, isRequiredDefault bool, isRequiredBack bool) (map[Lang]string, error) {
	out := make(map[Lang]string)
	for l, v := range in {
		l2 := Lang(l)
		if v != "" {
			if err := ValidateLang(l2); err != nil {
				return nil, err
			}
			out[l2] = v
		}
	}
	if isRequiredDefault {
		if _, ok := out[DefaultLanguage]; !ok {
			err := errors.New(string(DefaultLanguage))
			return nil, errors.Wrap(err, t.T("缺少默认语言"))
		}
	}
	if isRequiredBack {
		if _, ok := out[BackLanguage]; !ok {
			err := errors.New(string(BackLanguage))
			return nil, errors.Wrap(err, t.T("缺少后台语言"))
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func GetLocal(in map[string]string, lang string) string {
	if lang != "" {
		if v, ok := in[lang]; ok {
			return v
		}
	}
	if v, ok := in[DefaultLanguage.Value()]; ok {
		return v
	}
	return ""

}

func MapsEqual(map1, map2 map[Lang]string) bool {
	if len(map1) != len(map2) {
		return false
	}

	for k, v := range map1 {
		if map2[k] != v {
			return false
		}
	}
	return true
}
