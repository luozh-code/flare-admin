package model

import "time"

type DDoSFlow struct {
    IP           string    `json:"ip"`
    Protocol     int       `json:"protocol"`
    FlowDuration int64     `json:"flowDuration"` // 单位：微秒
    FwdPackets   int       `json:"fwdPackets"`
    FlowType     string    `json:"flowType"`     // 正常流量 / 攻击类型
    Time         time.Time `json:"time"`         // 流量记录时间
}
