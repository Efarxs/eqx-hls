# EQX HLS - 易企秀游戏分数提交工具

[![Go Version](https://img.shields.io/badge/Go-1.23.8+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## 项目简介

EQX HLS 是一个用于华莱士小程序中易企秀小游戏分数提交的 Go 语言工具。该工具实现了易企秀平台的加密算法和API交互逻辑，可以自动完成游戏分数提交和抽奖功能。

## 主要功能

- 🎮 **游戏分数提交**：自动完成易企秀小游戏分数提交，无需手动操作
- 🎁 **抽奖功能**：支持易企秀小游戏的抽奖功能
- 🔐 **加密算法实现**：完整实现了易企秀平台的多种加密算法
- 📱 **模拟微信环境**：模拟微信小程序环境，支持完整的请求头和参数

## 项目结构

```
eqx-hls/
├── main.go              # 主程序入口
├── pkg/
│   └── eqx/
│       ├── client.go    # 客户端配置和初始化
│       ├── eqx.go       # 核心API交互逻辑
│       ├── types.go     # 数据结构定义
│       └── utils.go     # 加密算法和工具函数
└── readme.md            # 项目文档
```

## 安装与使用

### 环境要求

- Go 1.23.8 或更高版本

### 安装步骤

1. 克隆仓库到本地：
```bash
git clone https://github.com/efarxs/eqx-hls.git
cd eqx-hls
```

2. 安装依赖：
```bash
go mod tidy
```

3. 运行程序：
```bash
go run main.go
```

### 配置说明

在运行程序前，需要修改 `main.go` 中的配置参数：

```go
// 配置encodeId
encodeId := ""  // 需要填写实际的encodeId
// 配置活动参数
code := "tz5hff33"         // 活动代码 https://hkkj.eqxiu.cn/v/384085?cc=tz5hff33 其中的cc参数即为code
creationId := 384085       // 活动ID https://hkkj.eqxiu.cn/v/384085?cc=tz5hff33 其中的384085即为creationId
pt := "1764152788000"      // 时间戳 这个无所谓的
```

### 使用示例

```go
// 创建客户端
client := eqx.NewClient(
    eqx.WithEncodeId(encodeId), 
    eqx.WithCode(code), 
    eqx.WithCreationId(creationId), 
    eqx.WithPt(pt)
)

// 执行游戏分数提交
score := 280 // 分数
game(client,score)

// 执行抽奖
lottery(client)
```

## API 文档

### 游戏相关

- `GetMsgs()` - 获取加密参数
- `GameStart(msgs)` - 开始游戏并返回请求参数
- `GameOver(score, msgs, param)` - 提交游戏分数

### 抽奖相关

- `Lottery()` - 执行抽奖操作

## 技术实现

### 加密算法

项目实现了易企秀平台的多种加密算法，包括：

1. 基于Base64的多重混淆加密
2. AES-CBC加密
3. 混合加密方案

### 请求处理

- 模拟微信小程序环境
- 自动处理请求头和Cookie
- 支持多种请求参数加密

## 免责声明

本项目仅供学习研究使用，请勿用于商业用途或任何非法活动。使用本工具所产生的一切后果由使用者承担。

## 许可证

本项目采用 [MIT 许可证](LICENSE)。

## 贡献

欢迎提交 Issue 和 Pull Request 来帮助改进项目。
