package main

import (
	"github.com/efarxs/eqx-hls/pkg/eqx"
	"log"
	"time"
)

func main() {
	// 配置encodeId
	encodeId := ""
	// 配置活动参数
	code := "tz5hff33"
	creationId := 384085
	pt := "1764152788000"
	client := eqx.NewClient(eqx.WithEncodeId(encodeId), eqx.WithCode(code), eqx.WithCreationId(creationId), eqx.WithPt(pt))

	// 抽奖
	//lottery(client)
	//lottery(client)
	//lottery(client)
	//lottery(client)

	// 游戏
	score := 280 // 分数 注意，分数是有作弊线的，请自行摸索
	game(client, score)
}

func game(client *eqx.Client, score int) {
	// 获取加密参数
	msgs, err := client.GetMsgs()
	if err != nil {
		log.Fatalf("获取加密参数失败: %v", err)
	}
	log.Printf("获取加密参数成功, msgs: %+v", msgs)
	// 获取requestParam
	requestParam, err := client.GameStart(msgs)
	if err != nil {
		log.Fatalf("获取requestParam失败: %v", err)
	}
	log.Printf("获取requestParam成功, requestParam: %+v 游戏开始，倒计时30s", requestParam)
	// 倒计时30s
	time.Sleep(30 * time.Second)
	// 游戏结束
	over, err := client.GameOver(score, msgs, requestParam)
	if err != nil {
		log.Fatalf("游戏结束失败: %v", err)
	}
	log.Printf("游戏结束, 本次分数: %d, 排名: %d, 记录编号: %s, 最好分数: %d", score, over.Rank, over.RecordNo, over.BestScore)
}

func lottery(client *eqx.Client) {
	// 获取加密参数
	msgs, err := client.GetMsgs()
	if err != nil {
		log.Fatalf("获取加密参数失败: %v", err)
	}
	log.Printf("获取加密参数成功, msgs: %+v", msgs)
	m, err := client.Lottery()
	if err != nil {
		log.Fatalf("抽奖失败: %v", err)
	}
	log.Printf("抽奖成功, 奖品: %s", m)
}
