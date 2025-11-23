# MyChain 快速使用指南

## 一、启动区块链

```bash
cd /Users/lxy/Desktop/lxy030988/mychain
ignite chain serve
```

等待编译和启动完成，你会看到类似以下输出：
- Cosmos SDK's version is: v0.53.4
- 区块链已启动
- API 服务器：http://localhost:1317
- RPC 服务器：http://localhost:26657

## 二、基本操作

### 1. 查看默认账户

启动时会自动创建两个账户，查看它们：

```bash
mychaind keys list
```

你会看到两个账户：
- alice
- bob

### 2. 查看账户余额

```bash
# 查看 alice 的余额
mychaind query bank balances $(mychaind keys show alice -a)

# 查看 bob 的余额
mychaind query bank balances $(mychaind keys show bob -a)
```

### 3. 铸造代币

```bash
# 铸造 1000 个代币给 alice
mychaind tx mychain mint-tokens 1000 $(mychaind keys show alice -a) \
  --from alice \
  --chain-id mychain \
  --yes

# 等待交易确认后查看余额
mychaind query bank balances $(mychaind keys show alice -a)
```

### 4. 转账代币

```bash
# 从 alice 转 100 个代币给 bob
mychaind tx mychain transfer-tokens 100 $(mychaind keys show bob -a) \
  --from alice \
  --chain-id mychain \
  --yes

# 查看 bob 的余额确认
mychaind query bank balances $(mychaind keys show bob -a)
```

### 5. 创建新账户

```bash
# 创建一个名为 charlie 的新账户
mychaind keys add charlie

# 查看新账户地址
mychaind keys show charlie -a
```

## 三、使用区块链浏览器

### 方法1：直接打开 HTML 文件

```bash
open /Users/lxy/Desktop/lxy030988/mychain/blockchain-explorer.html
```

### 方法2：使用 Python 简单服务器

```bash
cd /Users/lxy/Desktop/lxy030988/mychain
python3 -m http.server 8000
```

然后在浏览器打开：http://localhost:8000/blockchain-explorer.html

### 浏览器功能

1. **网络统计**
   - 当前区块高度
   - 总交易数
   - 网络状态

2. **最新区块**
   - 查看最近 10 个区块
   - 区块高度、时间、交易数
   - 区块 Hash 和验证器信息

3. **代币操作**
   - 提供铸币和转账的命令提示
   - 显示如何使用 CLI 进行操作

## 四、验证器（矿工）操作

### 查看验证器信息

```bash
# 查看所有验证器
mychaind query staking validators

# 查看验证器详情（alice 作为验证器）
mychaind query staking validator $(mychaind keys show alice --bech val -a)
```

### 查看区块生产情况

```bash
# 查看节点状态
curl http://localhost:26657/status | jq

# 查看最新区块
curl http://localhost:26657/block | jq
```

## 五、常用 API 查询

### REST API (端口 1317)

```bash
# 1. 查询节点信息
curl http://localhost:1317/cosmos/base/tendermint/v1beta1/node_info

# 2. 查询最新区块
curl http://localhost:1317/cosmos/base/tendermint/v1beta1/blocks/latest

# 3. 查询账户余额（替换地址）
curl http://localhost:1317/cosmos/bank/v1beta1/balances/mychain1...

# 4. 查询验证器列表
curl http://localhost:1317/cosmos/staking/v1beta1/validators
```

### RPC API (端口 26657)

```bash
# 1. 节点状态
curl http://localhost:26657/status

# 2. 查询特定高度的区块
curl http://localhost:26657/block?height=100

# 3. 区块链信息
curl http://localhost:26657/blockchain?minHeight=1&maxHeight=100

# 4. 查询交易
curl http://localhost:26657/tx?hash=0x...
```

## 六、故障排查

### 问题1：端口被占用

```bash
# 查看端口占用
lsof -i :1317
lsof -i :26657

# 杀掉占用进程
kill -9 <PID>
```

### 问题2：重置区块链

```bash
# 停止区块链 (Ctrl+C)
# 然后重置并重启
ignite chain serve --reset-once
```

### 问题3：查看日志

```bash
# 区块链日志在终端直接显示
# 或查看 ~/.mychain/ 目录下的日志文件
```

### 问题4：账户没有余额

初始账户可能需要铸币才有余额。使用铸币命令给账户添加代币。

## 七、开发和测试

### 修改代码后重新编译

```bash
# 停止当前运行的链 (Ctrl+C)
# 重新编译和启动
ignite chain serve
```

### 运行测试

```bash
cd /Users/lxy/Desktop/lxy030988/mychain
go test ./...
```

### 生成新的消息类型

```bash
ignite scaffold message <message-name> <field1>:<type1> <field2>:<type2> --module mychain
```

## 八、项目结构说明

```
mychain/
├── app/                          # 应用程序配置
├── cmd/mychaind/                 # CLI 命令
├── proto/mychain/mychain/v1/     # Protobuf 定义
│   ├── tx.proto                  # 交易消息
│   ├── query.proto               # 查询接口
│   └── genesis.proto             # 创世状态
├── x/mychain/                    # 自定义模块
│   ├── keeper/                   # 业务逻辑
│   │   ├── msg_server_mint_tokens.go
│   │   └── msg_server_transfer_tokens.go
│   ├── types/                    # 类型定义
│   └── module/                   # 模块注册
├── blockchain-explorer.html      # 区块链浏览器
└── README.md                     # 项目文档
```

## 九、实用技巧

### 1. 自动补全

```bash
# 为 mychaind 添加自动补全
mychaind completion bash > /etc/bash_completion.d/mychaind
```

### 2. 查看交易哈希

```bash
# 发送交易时获取 txhash
mychaind tx mychain mint-tokens 1000 $(mychaind keys show alice -a) \
  --from alice \
  --chain-id mychain \
  --yes \
  -o json | jq -r '.txhash'
```

### 3. 查看特定交易详情

```bash
# 使用交易哈希查询
mychaind query tx <TXHASH>
```

### 4. 导出私钥（谨慎操作）

```bash
# 导出账户私钥
mychaind keys export alice
```

### 5. 从助记词恢复账户

```bash
# 恢复账户
mychaind keys add recovered-account --recover
# 然后输入助记词
```

## 十、下一步

1. 尝试创建更多账户并进行转账
2. 修改代码添加新功能
3. 部署多节点测试网络
4. 集成前端应用
5. 添加智能合约支持

## 帮助和支持

- Cosmos SDK 文档：https://docs.cosmos.network/
- Ignite CLI 文档：https://docs.ignite.com/
- 项目位置：/Users/lxy/Desktop/lxy030988/mychain

---

**享受你的区块链开发之旅！**
