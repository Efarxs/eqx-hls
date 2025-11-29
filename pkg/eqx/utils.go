package eqx

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"math/rand"
	"strconv"
	"time"
)

// encryptData 主加密函数，根据getS().encryptMethod选择不同的加密方法
func encryptData(str interface{}, ic string) string {
	m, _ := strconv.Atoi(getS(ic).EncryptMethod)
	return encryptMethodList[m-1](str, ic)
}

// pkcs7Pad 实现PKCS7填充
func pkcs7Pad(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// getJoin 在字符串a的指定位置b插入一个随机字符串
func getJoin(a string, b int) string {
	return a[:b] + ab(b) + a[b:]
}

// base64 对输入进行Base64编码
func customBase64(s interface{}) string {
	switch v := s.(type) {
	case string:
		return base64.StdEncoding.EncodeToString([]byte(v))
	default:
		jsonBytes, _ := json.Marshal(v)
		return base64.StdEncoding.EncodeToString(jsonBytes)
	}
}

// getS 解析ic字符串，获取加密配置
func getS(ic string) SConfig {
	allObfuscateString := []byte(ic)
	startObfuscateString := []byte(ic[:16])

	encryptMethod := ic[16:17]
	obfuscateA, _ := strconv.Atoi(ic[17:19])
	obfuscateB, _ := strconv.Atoi(ic[19:21])
	obfuscateC, _ := strconv.Atoi(ic[21:23])
	endObfuscateString := ic[23:]

	return SConfig{
		StartObfuscateString: startObfuscateString,
		ObfuscateA:           obfuscateA,
		ObfuscateB:           obfuscateB,
		ObfuscateC:           obfuscateC,
		EndObfuscateString:   endObfuscateString,
		EncryptMethod:        encryptMethod,
		AllObfuscateString:   allObfuscateString,
	}
}

// aesEncrypt 对数据进行AES-CBC加密，并返回Base64编码的字符串
func aesEncrypt(plaintext []byte, key, iv []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	blockSize := block.BlockSize()
	plaintext = pkcs7Pad(plaintext, blockSize)

	cbc := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(plaintext))
	cbc.CryptBlocks(ciphertext, plaintext)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// encryptMethodList 5个不同的加密函数
var encryptMethodList = []func(interface{}, string) string{
	func(str interface{}, ic string) string {
		s := getS(ic)
		obfuscateA := s.ObfuscateA
		obfuscateB := s.ObfuscateB
		obfuscateC := s.ObfuscateC

		a := getJoin(customBase64(str), obfuscateA)
		b := getJoin(customBase64(a), obfuscateB)
		return getJoin(customBase64(b), obfuscateC)
	},
	func(str interface{}, ic string) string {
		s := getS(ic)
		startObfuscateString := s.StartObfuscateString
		allObfuscateString := s.AllObfuscateString

		encrypted, _ := aesEncrypt([]byte(customBase64(str)), allObfuscateString, startObfuscateString)
		return encrypted
	},
	func(str interface{}, ic string) string {
		s := getS(ic)
		obfuscateA := s.ObfuscateA
		obfuscateC := s.ObfuscateC
		startObfuscateString := s.StartObfuscateString
		allObfuscateString := s.AllObfuscateString

		_0x95794a := getJoin(customBase64(str), obfuscateA)
		encrypted, _ := aesEncrypt([]byte(_0x95794a), allObfuscateString, startObfuscateString)
		return getJoin(encrypted, obfuscateC)
	},
	func(str interface{}, ic string) string {
		s := getS(ic)
		_0x87fe63 := s.ObfuscateC
		startObfuscateString := s.StartObfuscateString
		allObfuscateString := s.AllObfuscateString

		ss := customBase64(str)
		encrypted, _ := aesEncrypt([]byte(ss), allObfuscateString, startObfuscateString)
		return getJoin(customBase64(encrypted), _0x87fe63)
	},
	func(str interface{}, ic string) string {
		s := getS(ic)
		startObfuscateString := s.StartObfuscateString
		allObfuscateString := s.AllObfuscateString

		ss := customBase64(str)
		r, _ := aesEncrypt([]byte(ss), allObfuscateString, startObfuscateString)
		encryptedAgain, _ := aesEncrypt([]byte(r), allObfuscateString, startObfuscateString)
		return encryptedAgain
	},
}

// getMsgsEncryptString 根据msgs对象生成一个加密字符串
func getMsgsEncryptString(msgs *Msgs) string {
	m1 := msgs.Msg1[:4]
	m2 := msgs.Msg2[4:8]
	m4 := msgs.Msg4[8:12]
	return m1 + m2 + m4 + ab(20)
}

// ab 生成指定长度的随机字符串
func ab(e int) string {
	rand.Seed(time.Now().UnixNano()) // 初始化随机数种子
	s := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	rs := make([]byte, e)
	for i := 0; i < e; i++ {
		rs[i] = s[rand.Intn(len(s))]
	}
	return string(rs)
}

// GenerateRandomStr 生成一个指定长度的随机字符串
func generateRandomStr(length int) string {
	var charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var seededRand = rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}
