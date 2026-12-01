package gorm_utils

import (
	"github.com/youthlin/t"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/gormutils/common_type"
)

const (
	// LangZhCN 简体中文 - 中国大陆
	LangZhCN Lang = "zh_CN"

	// LangEnUS 英语 - 美国
	LangEnUS Lang = "en_US"

	// LangJa 日语 - 日本
	LangJa Lang = "ja"

	// LangRu 俄语 - 俄罗斯
	LangRu Lang = "ru"

	// LangFr 法语 - 法国
	LangFr Lang = "fr"

	// LangEs 西班牙语 - 西班牙
	LangEs Lang = "es"

	// LangPt 葡萄牙语 - 葡萄牙
	LangPt Lang = "pt"

	// LangAr 阿拉伯语 - 阿拉伯联合国
	LangAr Lang = "ar"

	// LangIt 意大利语 - 意大利
	LangIt Lang = "it"

	// LangTr 土耳其语 - 土耳其
	LangTr Lang = "tr"

	// LangVi 越南语 - 越南
	LangVi Lang = "vi"

	// LangTh 泰语 - 泰国
	LangTh Lang = "th"

	// LangKo 韩语 - 韩国
	LangKo Lang = "ko"

	// LangDe 德语 - 德国
	LangDe Lang = "de"

	// LangKka 哈萨克语 - 哈萨克
	LangKka Lang = "kka"

	// LangAf 南非荷兰语 - 南非
	LangAf Lang = "af"

	// LangAm 阿姆哈拉语 - 埃及
	LangAm Lang = "am"

	// LangAz 阿塞拜疆语 - 阿塞拜疆
	LangAz Lang = "az"

	// LangCa 加泰罗尼亚语 - 加泰罗尼亚
	LangCa Lang = "ca"

	// LangCs 捷克语 - 捷克
	LangCs Lang = "cs"

	// LangDa 丹麦语 - 丹麦
	LangDa Lang = "da"

	// LangEl 希腊语 - 希腊
	LangEl Lang = "el"

	// LangFa 波斯语 - 伊朗
	LangFa Lang = "fa"

	// LangFi 芬兰语 - 芬兰
	LangFi Lang = "fi"

	// LangHe 希伯来语 - 希伯来
	LangHe Lang = "he"

	// LangHi 印地语 - 印度
	LangHi Lang = "hi"

	// LangHr 克罗地亚语 - 克罗地亚
	LangHr Lang = "hr"

	// LangHu 匈牙利语 - 匈牙利
	LangHu Lang = "hu"

	// LangHy 亚美尼亚语 - 亚美尼亚
	LangHy Lang = "hy"

	// LangId 印尼语 - 印度尼西亚
	LangId Lang = "id"

	// LangIs 冰岛语 - 冰岛
	LangIs Lang = "is"

	// LangTl 塔加路语（菲律宾） - 菲律宾
	LangTl Lang = "tl"

	// LangRo 罗马尼亚语 - 罗马尼亚
	LangRo Lang = "ro"

	// LangKm 高棉语 - 柬埔寨
	LangKm Lang = "km"

	// LangLo 老挝语 - 老挝
	LangLo Lang = "lo"

	// LangLt 立陶宛语 - 立陶宛
	LangLt Lang = "lt"

	// LangLv 拉脱维亚语 - 拉脱维亚
	LangLv Lang = "lv"

	// LangMl 马拉雅拉姆语 - 印度
	LangMl Lang = "ml"

	// LangMr 马拉地语 - 马拉地
	LangMr Lang = "mr"

	// LangNb 挪威语 - 挪威
	LangNb Lang = "nb"

	// LangNe 尼泊尔语 - 尼泊尔
	LangNe Lang = "ne"

	// LangNl 荷兰语 - 荷兰
	LangNl Lang = "nl"

	// LangPl 波兰语 - 波兰
	LangPl Lang = "pl"

	// LangSi 僧伽罗语 - 斯里兰卡
	LangSi Lang = "si"

	// LangSk 斯洛伐克语 - 斯洛伐克
	LangSk Lang = "sk"

	// LangSl 斯洛伐克语 - 斯洛伐克
	LangSl Lang = "sl"

	// LangSr 塞尔维亚语 - 塞尔维亚
	LangSr Lang = "sr"

	// LangSu 巽他语 - 巽他
	LangSu Lang = "su"

	// LangSv 瑞典语 - 瑞典
	LangSv Lang = "sv"

	// LangSw 斯瓦希里语 - 斯瓦希里
	LangSw Lang = "sw"

	// LangTa 泰米尔语 - 泰米尔
	LangTa Lang = "ta"

	// LangTe 泰卢固语 - 泰卢固
	LangTe Lang = "te"

	// LangJv 爪哇语 - 爪哇
	LangJv Lang = "jv"

	// LangMs 马来语 - 马来
	LangMs Lang = "ms"

	// LangUk 乌克兰语 - 乌克兰
	LangUk Lang = "uk"

	// LangUr 乌尔都语 - 乌尔都
	LangUr Lang = "ur"

	// LangZu 祖鲁语 - 祖鲁
	LangZu Lang = "zu"

	// LangMn 蒙古语(内蒙语) - 蒙古
	LangMn Lang = "mn"

	// LangMy 缅甸语 - 缅甸
	LangMy Lang = "my"

	// LangNm 蒙古语(外蒙语) - 蒙古
	LangNm Lang = "nm"

	// LangPs 巴斯克语 - 巴斯克
	LangPs Lang = "ps"

	// LangHa 豪萨语 - 豪萨
	LangHa Lang = "ha"

	// LangUz 乌兹别克语 - 乌兹别克
	LangUz Lang = "uz"

	// LangTk 土库曼语 - 土库曼
	LangTk Lang = "tk"

	// LangTg 塔吉克语 - 塔吉克
	LangTg Lang = "tg"

	// LangBg 保加利亚语 - 保加利亚
	LangBg Lang = "bg"

	// LangZhTW 繁體中文 - 台湾/香港
	LangZhTW Lang = "zh_TW"

	// LangBs 波斯语 - 波斯
	LangBs Lang = "bs"

	// LangBn 孟加拉语 - 孟加拉国
	LangBn Lang = "bn"

	// LangKa 格鲁吉亚语 - 格鲁吉亚
	LangKa Lang = "ka"
)

// LangList 语言列表
var LangList = []LangStruct{
	{
		AliasList: []Lang{"zh_CN", "zh", "cn"},
		Lang:      LangZhCN,
		Name:      t.T("简体中文"),
		Area:      t.T("中国"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagAdmin:    common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"en_US", "en"},
		Lang:      LangEnUS,
		Name:      t.T("英语"),
		Area:      t.T("美国"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagAdmin:    common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"es_ES", "es"},
		Lang:      LangEs,
		Name:      t.T("西班牙语"),
		Area:      t.T("西班牙/墨西哥"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"ja_JP", "jp", "ja"},
		Lang:      LangJa,
		Name:      t.T("日语"),
		Area:      t.T("日本"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"ru_RU", "ru"},
		Lang:      LangRu,
		Name:      t.T("俄语"),
		Area:      t.T("俄罗斯"),
		Supports:  map[common_type.ServicesTag]common_type.EnableStatus{},
	},
	{
		AliasList: []Lang{"fr_FR", "fr"},
		Lang:      LangFr,
		Name:      t.T("法语"),
		Area:      t.T("法国"),
		Supports:  map[common_type.ServicesTag]common_type.EnableStatus{},
	},
	{
		AliasList: []Lang{"pt_PT", "pt_BR", "pt"},
		Lang:      LangPt,
		Name:      t.T("葡萄牙语"),
		Area:      t.T("葡萄牙/巴西"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"ar_AR", "ar_EG", "ar"},
		Lang:      LangAr,
		Name:      t.T("阿拉伯语"),
		Area:      t.T("阿拉伯联合国"),
		Supports:  map[common_type.ServicesTag]common_type.EnableStatus{},
	},
	{
		AliasList: []Lang{"it_IT", "it_CH", "it"},
		Lang:      LangIt,
		Name:      t.T("意大利语"),
		Area:      t.T("意大利"),
	},
	{
		AliasList: []Lang{"tr_TR", "tr"},
		Lang:      LangTr,
		Name:      t.T("土耳其语"),
		Area:      t.T("土耳其"),
	},
	{
		AliasList: []Lang{"vi_VN", "vi", "vn"},
		Lang:      LangVi,
		Name:      t.T("越南语"),
		Area:      t.T("越南"),

		Supports: map[common_type.ServicesTag]common_type.EnableStatus{},
	},
	{
		AliasList: []Lang{"th_TH", "th"},
		Lang:      LangTh,
		Name:      t.T("泰语"),
		Area:      t.T("泰国"),
	},
	{
		AliasList: []Lang{"ko_KR", "ko", "kr"},
		Lang:      LangKo,
		Name:      t.T("韩语"),
		Area:      t.T("韩国"),
	},
	{
		AliasList: []Lang{"de_DE", "de"},
		Lang:      LangDe,
		Name:      t.T("德语"),
		Area:      t.T("德国"),
	},
	{
		AliasList: []Lang{"kka"},
		Lang:      LangKka,
		Name:      t.T("哈萨克语"),
		Area:      t.T("哈萨克"),
	},
	{
		AliasList: []Lang{"af_ZA", "af"},
		Lang:      LangAf,
		Name:      t.T("南非荷兰语"),
		Area:      t.T("南非"),
	},
	{
		AliasList: []Lang{"am"},
		Lang:      LangAm,
		Name:      t.T("阿姆哈拉语"),
		Area:      t.T("埃及"),
	},
	{
		AliasList: []Lang{"az"},
		Lang:      LangAz,
		Name:      t.T("阿塞拜疆语"),
		Area:      t.T("阿塞拜疆"),
	},
	{
		AliasList: []Lang{"bn"},
		Lang:      LangBn,
		Name:      t.T("孟加拉语"),
		Area:      t.T("孟加拉国"),
	},
	{
		AliasList: []Lang{"ca"},
		Lang:      LangCa,
		Name:      t.T("加泰罗尼亚语"),
		Area:      t.T("加泰罗尼亚"),
	},
	{
		AliasList: []Lang{"cs"},
		Lang:      LangCs,
		Name:      t.T("捷克语"),
		Area:      t.T("捷克"),
	},
	{
		AliasList: []Lang{"da"},
		Lang:      LangDa,
		Name:      t.T("丹麦语"),
		Area:      t.T("丹麦"),
	},
	{
		AliasList: []Lang{"el"},
		Lang:      LangEl,
		Name:      t.T("希腊语"),
		Area:      t.T("希腊"),
	},
	{
		AliasList: []Lang{"fa_IR", "fa"},
		Lang:      LangFa,
		Name:      t.T("波斯语"),
		Area:      t.T("伊朗"),
	},
	{
		AliasList: []Lang{"fi"},
		Lang:      LangFi,
		Name:      t.T("芬兰语"),
		Area:      t.T("芬兰"),
	},
	{
		AliasList: []Lang{"he"},
		Lang:      LangHe,
		Name:      t.T("希伯来语"),
		Area:      t.T("希伯来"),
	},
	{
		AliasList: []Lang{"hi_IN", "hi"},
		Lang:      LangHi,
		Name:      t.T("印地语"),
		Area:      t.T("印度"),
	},
	{
		AliasList: []Lang{"hr_HR", "hr"},
		Lang:      LangHr,
		Name:      t.T("克罗地亚语"),
		Area:      t.T("克罗地亚"),
	},
	{
		AliasList: []Lang{"hu"},
		Lang:      LangHu,
		Name:      t.T("匈牙利语"),
		Area:      t.T("匈牙利"),
	},
	{
		AliasList: []Lang{"hy"},
		Lang:      LangHy,
		Name:      t.T("亚美尼亚语"),
		Area:      t.T("亚美尼亚"),
	},
	{
		AliasList: []Lang{"id_ID", "id"},
		Lang:      LangId,
		Name:      t.T("印尼语"),
		Area:      t.T("印度尼西亚"),
	},
	{
		AliasList: []Lang{"is_IS", "is"},
		Lang:      LangIs,
		Name:      t.T("冰岛语"),
		Area:      t.T("冰岛"),
	},
	{
		AliasList: []Lang{"tl"},
		Lang:      LangTl,
		Name:      t.T("塔加路语（菲律宾）"),
		Area:      t.T("菲律宾"),
	},
	{
		AliasList: []Lang{"ro"},
		Lang:      LangRo,
		Name:      t.T("罗马尼亚语"),
		Area:      t.T("罗马尼亚"),
	},
	{
		AliasList: []Lang{"ka"},
		Lang:      LangKa,
		Name:      t.T("格鲁吉亚语"),
		Area:      t.T("格鲁吉亚"),
	},
	{
		AliasList: []Lang{"km_KH", "km"},
		Lang:      LangKm,
		Name:      t.T("高棉语"),
		Area:      t.T("柬埔寨"),
	},
	{
		AliasList: []Lang{"lo"},
		Lang:      LangLo,
		Name:      t.T("老挝语"),
		Area:      t.T("老挝"),
	},
	{
		AliasList: []Lang{"lt"},
		Lang:      LangLt,
		Name:      t.T("立陶宛语"),
		Area:      t.T("立陶宛"),
	},
	{
		AliasList: []Lang{"lv"},
		Lang:      LangLv,
		Name:      t.T("拉脱维亚语"),
		Area:      t.T("拉脱维亚"),
	},
	{
		AliasList: []Lang{"ml"},
		Lang:      LangMl,
		Name:      t.T("马拉雅拉姆语"),
		Area:      t.T("印度"),
	},
	{
		AliasList: []Lang{"mr"},
		Lang:      LangMr,
		Name:      t.T("马拉地语"),
		Area:      t.T("马拉地"),
	},
	{
		AliasList: []Lang{"nb_NO", "nb"},
		Lang:      LangNb,
		Name:      t.T("挪威语"),
		Area:      t.T("挪威"),
	},
	{
		AliasList: []Lang{"ne_NP", "ne"},
		Lang:      LangNe,
		Name:      t.T("尼泊尔语"),
		Area:      t.T("尼泊尔"),
	},
	{
		AliasList: []Lang{"nl_NL", "nl"},
		Lang:      LangNl,
		Name:      t.T("荷兰语"),
		Area:      t.T("荷兰"),
	},
	{
		AliasList: []Lang{"pl_PL", "pl"},
		Lang:      LangPl,
		Name:      t.T("波兰语"),
		Area:      t.T("波兰"),
	},
	{
		AliasList: []Lang{"si_LK", "si"},
		Lang:      LangSi,
		Name:      t.T("僧伽罗语"),
		Area:      t.T("斯里兰卡"),
	},
	{
		AliasList: []Lang{"sk_SK", "sk"},
		Lang:      LangSk,
		Name:      t.T("斯洛伐克语"),
		Area:      t.T("斯洛伐克"),
	},
	{
		AliasList: []Lang{"sl_SI", "sl"},
		Lang:      LangSl,
		Name:      t.T("斯洛伐克语"),
		Area:      t.T("斯洛伐克"),
	},
	{
		AliasList: []Lang{"sr_RS", "sr"},
		Lang:      LangSr,
		Name:      t.T("塞尔维亚语"),
		Area:      t.T("塞尔维亚"),
	},
	{
		AliasList: []Lang{"su"},
		Lang:      LangSu,
		Name:      t.T("巽他语"),
		Area:      t.T("巽他"),
	},
	{
		AliasList: []Lang{"sv_SE", "sv"},
		Lang:      LangSv,
		Name:      t.T("瑞典语"),
		Area:      t.T("瑞典"),
	},
	{
		AliasList: []Lang{"sw"},
		Lang:      LangSw,
		Name:      t.T("斯瓦希里语"),
		Area:      t.T("斯瓦希里"),
	},
	{
		AliasList: []Lang{"ta_IN", "ta"},
		Lang:      LangTa,
		Name:      t.T("泰米尔语"),
		Area:      t.T("泰米尔"),
	},
	{
		AliasList: []Lang{"te_IN", "te"},
		Lang:      LangTe,
		Name:      t.T("泰卢固语"),
		Area:      t.T("泰卢固"),
	},
	{
		AliasList: []Lang{"jv_ID", "jv"},
		Lang:      LangJv,
		Name:      t.T("爪哇语"),
		Area:      t.T("爪哇"),
	},
	{
		AliasList: []Lang{"ms_MY", "ms"},
		Lang:      LangMs,
		Name:      t.T("马来语"),
		Area:      t.T("马来"),
	},
	{
		AliasList: []Lang{"uk_UA", "uk"},
		Lang:      LangUk,
		Name:      t.T("乌克兰语"),
		Area:      t.T("乌克兰"),
	},
	{
		AliasList: []Lang{"ur_PK", "ur"},
		Lang:      LangUr,
		Name:      t.T("乌尔都语"),
		Area:      t.T("乌尔都"),
	},
	{
		AliasList: []Lang{"zu_ZA", "zu"},
		Lang:      LangZu,
		Name:      t.T("祖鲁语"),
		Area:      t.T("祖鲁"),
	},
	{
		AliasList: []Lang{"mn_MN", "mn"},
		Lang:      LangMn,
		Name:      t.T("蒙古语(内蒙语)"),
		Area:      t.T("蒙古"),
	},
	{
		AliasList: []Lang{"my_MM", "my"},
		Lang:      LangMy,
		Name:      t.T("缅甸语"),
		Area:      t.T("缅甸"),
	},
	{
		AliasList: []Lang{"nm_NP", "nm"},
		Lang:      LangNm,
		Name:      t.T("蒙古语(外蒙语)"),
		Area:      t.T("蒙古"),
	},
	{
		AliasList: []Lang{"ps_AF", "ps"},
		Lang:      LangPs,
		Name:      t.T("巴斯克语"),
		Area:      t.T("巴斯克"),
	},
	{
		AliasList: []Lang{"ha_Latn_NG", "ha_Latn", "ha"},
		Lang:      LangHa,
		Name:      t.T("豪萨语"),
		Area:      t.T("豪萨"),
	},
	{
		AliasList: []Lang{"uz_UZ", "uz"},
		Lang:      LangUz,
		Name:      t.T("乌兹别克语"),
		Area:      t.T("乌兹别克"),
	},
	{
		AliasList: []Lang{"tk_TM", "tk"},
		Lang:      LangTk,
		Name:      t.T("土库曼语"),
		Area:      t.T("土库曼"),
	},
	{
		AliasList: []Lang{"tg_TJ", "tg"},
		Lang:      LangTg,
		Name:      t.T("塔吉克语"),
		Area:      t.T("塔吉克"),
	},
	{
		AliasList: []Lang{"bg_BG", "bg"},
		Lang:      LangBg,
		Name:      t.T("保加利亚语"),
		Area:      t.T("保加利亚"),
	},
	{
		AliasList: []Lang{"zh_TW", "zh_HK", "tw", "tc"},
		Lang:      LangZhTW,
		Name:      t.T("繁體中文"),
		Area:      t.T("台湾/香港"),
		Supports: map[common_type.ServicesTag]common_type.EnableStatus{
			common_type.ServicesTagAPP:      common_type.Enabled,
			common_type.ServicesTagH5:       common_type.Enabled,
			common_type.ServicesTagFaq:      common_type.Enabled,
			common_type.ServicesTagActivity: common_type.Enabled,
		},
	},
	{
		AliasList: []Lang{"bs_BA", "bs"},
		Lang:      LangBs,
		Name:      t.T("波斯语"),
		Area:      t.T("波斯"),
	},
}
