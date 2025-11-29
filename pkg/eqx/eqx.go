package eqx

import (
	"fmt"
	"github.com/tidwall/gjson"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Lottery 抽奖
func (c *Client) Lottery() (*Prize, error) {
	u := "https://hkkj.eqxiu.cn/api/preview/hd/lottery/start"
	postData := url.Values{}
	postData.Set("creationId", fmt.Sprintf("%d", c.creationId))
	postData.Set("pt", c.pt)
	postData.Set("code", c.code)
	postData.Set("channelKey", "EQX_DEFAULT_CHANNEL")
	postData.Set("actKey", "")
	postData.Set("authType", "3")
	postData.Set("openId", "")
	postData.Set("encodeId", c.encodeId)

	res, err := c.request("POST", u, strings.NewReader(postData.Encode()), map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})

	if err != nil {
		return nil, fmt.Errorf("failed to Lottery: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Lottery body: %v", err)
	}
	parse := gjson.ParseBytes(body)
	if !parse.Get("obj.prizeName").Exists() {
		return nil, fmt.Errorf("failed to Lottery: %s", parse.Get("msg").String())
	}
	return &Prize{
		Name:      parse.Get("obj.prizeName").String(),
		LevelName: parse.Get("obj.levelName").String(),
	}, nil
}

// GameOver 游戏结束 提交成绩
func (c *Client) GameOver(score int, msgs *Msgs, param *RequestParam) (*GameOver, error) {
	u := "https://hkkj.eqxiu.cn/api/preview/game/score/save"
	payload := map[string]interface{}{
		"score":      score,
		"code":       c.code,
		"creationId": c.creationId,
		"startKey":   "",
		"channelKey": "EQX_DEFAULT_CHANNEL",
		"encodeId":   c.encodeId,
		"pt":         c.pt,
	}
	enc := encryptData(payload, param.Ic)
	postData := url.Values{}
	postData.Add("data", enc)

	requestToken := getMsgsEncryptString(msgs)
	res, err := c.request("POST", u, strings.NewReader(postData.Encode()), map[string]string{
		"x-request-token": requestToken,
		"Content-Type":    "application/x-www-form-urlencoded",
		"x-request-id":    param.Id,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to GameOver: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read GameOver body: %v", err)
	}
	parse := gjson.ParseBytes(body)
	if !parse.Get("obj.bestScore").Exists() {
		return nil, fmt.Errorf("failed to GameOver: %s", parse.Get("msg").String())
	}
	return &GameOver{
		BestScore: parse.Get("obj.bestScore").Int(),
		RecordNo:  parse.Get("obj.recordNo").String(),
		Rank:      parse.Get("obj.rank").Int(),
	}, nil
}

// GameStart 开始游戏 并返回x-request-ic 和 x-request-id
func (c *Client) GameStart(msgs *Msgs) (*RequestParam, error) {
	u := "https://hkkj.eqxiu.cn/api/preview/game/lottery/start"
	postData := url.Values{}
	postData.Set("encodeId", c.encodeId)
	postData.Set("code", c.code)
	postData.Set("creationId", strconv.Itoa(c.creationId))
	postData.Set("actKey", "")
	postData.Set("channelKey", "EQX_DEFAULT_CHANNEL")
	postData.Set("pt", c.pt)

	requestToken := getMsgsEncryptString(msgs)
	res, err := c.request("POST", u, strings.NewReader(postData.Encode()), map[string]string{
		"x-request-token": requestToken,
		"Content-Type":    "application/x-www-form-urlencoded",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to GameStart: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read GameStart body: %v", err)
	}
	parse := gjson.ParseBytes(body)
	if !parse.Get("map.dayChance").Exists() {
		return nil, fmt.Errorf("failed to GameStart: %s", parse.Get("msg").String())
	}
	// 获取响应头x-request-ic
	return &RequestParam{
		Ic: res.Header.Get("x-request-ic"),
		Id: res.Header.Get("x-request-id"),
	}, nil
}

// GetMsgs 获取Msgs
func (c *Client) GetMsgs() (*Msgs, error) {
	u := fmt.Sprintf("https://hkkj.eqxiu.cn/api/preview/authorize/visitor?code=%s&creationId=%d&visitorKey=visitorKey_%s&encodeId=%s&creationCode=%s", c.code, c.creationId, c.code, c.encodeId, c.code)

	res, err := c.request("GET", u, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get msgs: %v", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read get msgs body: %v", err)
	}

	if !gjson.GetBytes(body, "obj.msg1").Exists() || !gjson.GetBytes(body, "obj.msg2").Exists() || !gjson.GetBytes(body, "obj.msg4").Exists() {
		return nil, fmt.Errorf("failed to get msg")
	}
	return &Msgs{
		Msg1: gjson.GetBytes(body, "obj.msg1").String(),
		Msg2: gjson.GetBytes(body, "obj.msg2").String(),
		Msg4: gjson.GetBytes(body, "obj.msg4").String(),
	}, nil
}

// request 内部统一请求入口
func (c *Client) request(method, url string, body io.Reader, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	cookies := fmt.Sprintf("AUTH_ENCODE_ID_375561=%s; _tracker_from_id_=; _tracker_from_user_=;  _tracker_share_level_=1; wx_encode_id=%s", c.encodeId, c.encodeId)

	req.Header.Add("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 MicroMessenger/8.0.62(0x18003e3a) NetType/WIFI Language/en miniProgram/wx412cd76eb766d89b")
	req.Header.Add("Accept", "application/json, text/plain, */*")
	req.Header.Add("sec-fetch-site", "same-origin")
	req.Header.Add("sec-fetch-dest", "empty")
	req.Header.Add("accept-language", "en-US,en;q=0.9")
	req.Header.Add("sec-fetch-mode", "cors")
	req.Header.Add("referer", "https://hkkj.eqxiu.cn/v/"+string(rune(c.creationId))+"?cc="+c.code)
	req.Header.Add("x-current-url", "https://hkkj.eqxiu.cn/v/"+string(rune(c.creationId))+"?cc="+c.code)
	req.Header.Add("Cookie", cookies)

	for k, v := range headers {
		req.Header.Add(k, v)
	}

	res, err := http.DefaultClient.Do(req)
	return res, err
}
