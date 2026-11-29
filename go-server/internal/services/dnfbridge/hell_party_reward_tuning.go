package dnfbridge

import (
	"os"
	"strconv"
	"strings"
)

// 本服补丁：深渊爆率热调（默认行为与上游完全一致）。
//
// 1) DNFBRIDGE_HELL_PARTY_REWARD_ROUTE=standard
//    线上客户端版本固定为 official-24.9；该版本默认走纯 PVF 原生结算，
//    稀有度闸门与史诗窗口都不参与。设为 standard 后改走标准奖励路径。
// 2) /runtime/hell-party-reward-scale.txt
//    chance = PVF rate × 倍率，每次投骰重新读文件，改完即时生效、不用重启。
const (
	hellPartyRewardRouteEnv = "DNFBRIDGE_HELL_PARTY_REWARD_ROUTE"
	hellPartyRewardScaleEnv = "DNFBRIDGE_HELL_PARTY_REWARD_SCALE"
	hellPartyRewardScaleMax = 1000
)

// hellPartyRewardScaleFile 是运行时倍率文件；单元测试会临时改写它。
var hellPartyRewardScaleFile = "/runtime/hell-party-reward-scale.txt"

// hellPartyRewardForceStandardRoute 让 official-24.9 客户端版本也走可配置的
// 标准奖励路径；未设置该变量时，行为与上游一致（走原生 PVF 结算）。
func hellPartyRewardForceStandardRoute() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(hellPartyRewardRouteEnv)), "standard")
}

// hellPartyRewardChanceScale 返回命中率倍率：优先读运行时文件，其次环境变量，
// 非法或缺省一律按 1（原版）处理，上限 1000。
func hellPartyRewardChanceScale() int64 {
	scale := int64(1)
	if raw, err := os.ReadFile(hellPartyRewardScaleFile); err == nil {
		first, _, _ := strings.Cut(string(raw), "\n")
		if parsed, convErr := strconv.ParseInt(strings.TrimSpace(first), 10, 64); convErr == nil && parsed > 0 {
			scale = parsed
		}
	} else if parsed, convErr := strconv.ParseInt(strings.TrimSpace(os.Getenv(hellPartyRewardScaleEnv)), 10, 64); convErr == nil && parsed > 0 {
		scale = parsed
	}
	if scale > hellPartyRewardScaleMax {
		scale = hellPartyRewardScaleMax
	}
	return scale
}
