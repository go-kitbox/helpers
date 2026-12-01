package gorm_utils

import (
	"github.com/youthlin/t"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/gormutils/common_type"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/gormutils/interface_type"
)

const (
	OptionAgentModeTemplate       = "AgentModeTemplate"       // 代理模板
	OptionAppMarket               = "AppMarket"               //  应用市场类型
	OptionAppStatus               = "AppStatus"               // 应用状态
	OptionChainType               = "ChainType"               //  主链
	OptionChangeType              = "ChangeType"              // 变帐记录类型
	OptionConfigTag               = "ConfigTag"               // 配制标识
	OptionCurrency                = "Currency"                // 币种
	OptionCryptocurrency          = "Cryptocurrency"          // 虚拟币种
	OptionCurrencyAll             = "CurrencyAll"             // 币种
	OptionCustomerServiceTemplate = "CustomerServiceTemplate" // 服务模板
	OptionDeviceType              = "DeviceType"              // 客户端类型
	OptionEnableStatus            = "EnableStatus"            //  启用禁用状态
	OptionServicesTag             = "ServicesTag"             // 服务功能 标识
	OptionShowStatus              = "ShowStatus"              //  显示状态
	OptionSkinTemplate            = "SkinTemplate"            // 皮肤
	OptionTimeZone                = "TimeZone"                //  时区
	OptionVipTemplate             = "VipTemplate"             // VIP模板
	OptionPopup                   = "Popup"                   // 弹窗
	OptionRedirect                = "Redirect"                // 跳转
	OptionMessageType             = "MessageType"             // 消息类型
	OptionSignStatus              = "SignStatus"              // 是否标记
	OptionWithdrawalStatus        = "WithdrawalStatus"        // 提佣状态
	OptionSettlementStatus        = "SettlementStatus"        // 结算状态
	OptionAgentStatus             = "AgentStatus"             // 代理状态
	OptionMessageStatus           = "MessageStatus"           // 消息读取状态
	OptionPublishStatus           = "PublishStatus"           // 发布状态
)

func OptionInside(type1 string, ts *t.Translations) []any {
	var (
		rs        []any
		dataStr   []interface_type.ItemStringInterface
		dataInt32 []interface_type.ItemInt32Interface
	)

	if type1 == OptionAgentModeTemplate {
		// AgentModeTemplate 代理模板
		dataStr = common_type.AgentModeTemplateMaps
	} else if type1 == OptionAppMarket {
		// AppMarket 应用市场类型
		dataStr = common_type.AppMarketMaps
	} else if type1 == OptionAppStatus {
		// AppStatus 应用状态
		dataInt32 = common_type.AppStatusMaps
	} else if type1 == OptionChainType {
		// ChainType 链
		dataStr = common_type.ChainTypeMaps
	} else if type1 == OptionChangeType {
		// ChangeType 变帐记录类型
		dataStr = common_type.ChangeTypeMaps
	} else if type1 == OptionConfigTag {
		//  ConfigTag 配制标识
		dataStr = common_type.ConfigTagMaps
	} else if type1 == OptionCurrency {
		// Currency 币种
		dataStr = common_type.CurrencyMaps
	} else if type1 == OptionCryptocurrency {
		// Currency 币种
		dataStr = common_type.CryptocurrencyMaps
	} else if type1 == OptionCurrencyAll {
		// Currency 币种
		dataStr = append(common_type.CurrencyMaps, common_type.CryptocurrencyMaps...)
	} else if type1 == OptionCustomerServiceTemplate {
		// CustomerServiceTemplate 服务模板
		dataStr = common_type.CustomerServiceTemplateMaps
	} else if type1 == OptionDeviceType {
		// DeviceType 客户端类型
		dataInt32 = common_type.DeviceTypeMaps
	} else if type1 == OptionEnableStatus {
		// EnableStatus 启用禁用状态
		dataInt32 = common_type.EnableStatusMaps
	} else if type1 == OptionServicesTag {
		// ServicesTag 服务功能 标识
		dataStr = common_type.ServicesTagMaps
	} else if type1 == OptionShowStatus {
		// ShowStatus 显示状态
		dataInt32 = common_type.ShowStatusMaps
	} else if type1 == OptionSkinTemplate {
		// SkinTemplate 皮肤
		dataStr = common_type.SkinTemplateMaps
	} else if type1 == OptionTimeZone {
		// TimeZone 时区
		dataStr = common_type.TimeZoneMaps
	} else if type1 == OptionVipTemplate {
		// VipTemplate VIP模板
		dataStr = common_type.VipTemplateMaps
	} else if type1 == OptionPopup {
		// PopupType 弹窗类型
		dataInt32 = common_type.PopupTypeMaps
	} else if type1 == OptionRedirect {
		// RedirectType 跳转类型
		dataInt32 = common_type.RedirectTypeMaps
	} else if type1 == OptionMessageType {
		// MessageType 消息类型
		dataInt32 = common_type.MessageTypeMaps
	} else if type1 == OptionSignStatus {
		// SignStatus 是否标记
		dataInt32 = common_type.SignStatusMaps
	} else if type1 == OptionWithdrawalStatus {
		// WithdrawalStatus 提佣状态
		dataInt32 = common_type.WithdrawalStatusMaps
	} else if type1 == OptionSettlementStatus {
		// SettlementStatus 结算状态
		dataInt32 = common_type.SettlementStatusMaps
	} else if type1 == OptionAgentStatus {
		// AgentStatus 代理状态
		dataInt32 = common_type.AgentStatusMaps
	} else if type1 == OptionMessageStatus {
		// MessageStatus 读取状态
		dataInt32 = common_type.MessageStatusMaps
	} else if type1 == OptionPublishStatus {
		// PublishStatus 发布状态
		dataInt32 = common_type.PublishStatusMaps
	}

	if len(dataStr) > 0 {
		for _, v := range dataStr {
			rs = append(rs, interface_type.ItemString{
				Value: v.Value(),
				Text:  ts.T(v.Text()),
			})
		}
	} else if len(dataInt32) > 0 {
		for _, v := range dataInt32 {
			rs = append(rs, interface_type.ItemInt32{
				Value: v.Value(),
				Text:  ts.T(v.Text()),
			})
		}
	}
	return rs
}

func Options(ts *t.Translations) map[string]string {
	return map[string]string{
		OptionAgentModeTemplate:       ts.T("代理模板"),    // 代理模板
		OptionAppMarket:               ts.T("应用市场类型"),  // 应用市场类型
		OptionAppStatus:               ts.T("应用状态"),    // 应用状态
		OptionChainType:               ts.T("主链"),      // 主链
		OptionChangeType:              ts.T("变帐记录类型"),  // 变帐记录类型
		OptionConfigTag:               ts.T("配制标识"),    // 配制标识
		OptionCurrency:                ts.T("币种"),      // 币种
		OptionCryptocurrency:          ts.T("虚拟币种"),    // 虚拟币种
		OptionCurrencyAll:             ts.T("币种"),      // 币种
		OptionCustomerServiceTemplate: ts.T("服务模板"),    // 服务模板
		OptionDeviceType:              ts.T("客户端类型"),   // 客户端类型
		OptionEnableStatus:            ts.T("启用禁用状态"),  // 启用禁用状态
		OptionServicesTag:             ts.T("服务功能 标识"), // 服务功能 标识
		OptionShowStatus:              ts.T("显示状态"),    // 显示状态
		OptionSkinTemplate:            ts.T("皮肤"),      // 皮肤
		OptionTimeZone:                ts.T("时区"),      // 时区
		OptionVipTemplate:             ts.T("VIP模板"),   // VIP模板
		OptionPopup:                   ts.T("弹窗"),      // 弹窗
		OptionRedirect:                ts.T("跳转"),      // 跳转
		OptionMessageType:             ts.T("消息类型"),    // 消息类型
		OptionSignStatus:              ts.T("是否标记"),    // 是否标记
		OptionWithdrawalStatus:        ts.T("提佣状态"),    // 提佣状态
		OptionSettlementStatus:        ts.T("结算状态"),    // 结算状态
		OptionAgentStatus:             ts.T("代理状态"),    // 代理状态
		OptionMessageStatus:           ts.T("消息读取状态"),  // 消息类型
		OptionPublishStatus:           ts.T("消息发布状态"),  // 发布状态
	}
}
