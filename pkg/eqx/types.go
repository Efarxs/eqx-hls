package eqx

// Msgs 通过visitor接口获得
type Msgs struct {
	Msg1 string `json:"msg1"`
	Msg2 string `json:"msg2"`
	Msg4 string `json:"msg4"`
}

// SConfig 存储加密算法必要参数
type SConfig struct {
	StartObfuscateString []byte
	ObfuscateA           int
	ObfuscateB           int
	ObfuscateC           int
	EndObfuscateString   string
	EncryptMethod        string
	AllObfuscateString   []byte
}

type GameOver struct {
	Rank      int64  // 排名
	RecordNo  string // 记录编号
	BestScore int64  // 最好的分数
}

type RequestParam struct {
	Ic string
	Id string
}

type Prize struct {
	Name      string
	LevelName string
}
