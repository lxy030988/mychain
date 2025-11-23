# 区块链完整流程详解

## 一、交易的生命周期

### 1. 交易创建阶段
```
用户 (Alice)
  ↓
创建交易消息 (MsgMintTokens)
  ↓
使用私钥签名
  ↓
广播到网络
```

**代码位置**：
- 消息定义：[proto/mychain/mychain/v1/tx.proto](proto/mychain/mychain/v1/tx.proto)
- 消息处理：[x/mychain/keeper/msg_server_mint_tokens.go](x/mychain/keeper/msg_server_mint_tokens.go:13)

---

### 2. 交易验证阶段

```
验证器接收交易
  ↓
验证签名 ✓
  ↓
验证账户余额 ✓
  ↓
检查 Gas 费 ✓
  ↓
放入内存池 (Mempool)
```

**验证器做的事情**：
```go
// 1. 验证签名
func (k Keeper) VerifySignature(tx Tx) error {
    // 验证签名是否有效
}

// 2. 检查账户序列号（防止重放攻击）
func (k Keeper) CheckSequence(addr Address) error {
    // 确保交易顺序正确
}

// 3. 检查余额
func (k Keeper) CheckBalance(addr Address, fee Coin) error {
    // 确保有足够的 Gas 费
}
```

---

### 3. 区块生产阶段

```
提议者（当前轮到的验证器）
  ↓
从 Mempool 选择交易
  ↓
按优先级排序（Gas 价格高的优先）
  ↓
执行交易（但不提交状态）
  ↓
打包成区块
  ↓
广播给其他验证器
```

**区块结构**：
```go
type Block struct {
    Header BlockHeader {
        Height       int64     // 区块高度
        Time         time.Time // 时间戳
        ProposerAddr Address   // 提议者地址
        AppHash      []byte    // 应用状态哈希
    }
    Data BlockData {
        Txs []Tx              // 交易列表
    }
    LastCommit Commit {       // 上一个区块的投票信息
        Signatures []Signature
    }
}
```

---

### 4. 共识投票阶段（Tendermint BFT）

```
┌─────────────────────────────────────────────┐
│  第一轮：Prevote（预投票）                   │
├─────────────────────────────────────────────┤
│  验证器 1: 投票 ✓ (同意区块)                │
│  验证器 2: 投票 ✓                           │
│  验证器 3: 投票 ✓                           │
│                                             │
│  如果 >2/3 投票同意 → 进入第二轮             │
└─────────────────────────────────────────────┘
         ↓
┌─────────────────────────────────────────────┐
│  第二轮：Precommit（预提交）                 │
├─────────────────────────────────────────────┤
│  验证器 1: 提交 ✓                           │
│  验证器 2: 提交 ✓                           │
│  验证器 3: 提交 ✓                           │
│                                             │
│  如果 >2/3 提交 → 区块最终确认               │
└─────────────────────────────────────────────┘
         ↓
     区块被写入链上
```

**为什么需要两轮投票？**
- **第一轮（Prevote）**：验证器表示"我看到这个区块了，并且它是有效的"
- **第二轮（Precommit）**：验证器表示"我确认要提交这个区块了"
- 这样可以防止网络分区导致的区块冲突

---

### 5. 状态更新阶段

```
区块确认后
  ↓
执行所有交易
  ↓
更新状态数据库
  ↓
计算新的状态根（AppHash）
  ↓
发放区块奖励给验证器
```

**你的铸币交易执行流程**：
```go
// x/mychain/keeper/msg_server_mint_tokens.go
func (k msgServer) MintTokens(ctx, msg) {
    // 1. 验证地址
    receiverAddr := ValidateAddress(msg.Receiver)

    // 2. 创建代币
    coins := sdk.NewCoins(sdk.NewCoin("token", amount))

    // 3. 铸造到模块账户
    k.bankKeeper.MintCoins(ctx, "mychain", coins)

    // 4. 转账到接收者
    k.bankKeeper.SendCoinsFromModuleToAccount(ctx, "mychain", receiverAddr, coins)

    // 5. 状态已更新！
}
```

---

## 二、Cosmos SDK 提供的核心功能

### 1. **账户模块 (x/auth)**
```go
// 功能
- 账户管理
- 签名验证
- 交易认证
- 序列号管理（防重放攻击）

// 使用
mychaind keys add alice     // 创建账户
mychaind keys list          // 查看账户
```

### 2. **银行模块 (x/bank)**
```go
// 功能
- 代币转账
- 余额查询
- 代币铸造/销毁
- 发送限制

// 你项目中的使用
k.bankKeeper.MintCoins(ctx, moduleName, coins)
k.bankKeeper.SendCoins(ctx, from, to, coins)
```

### 3. **质押模块 (x/staking)**
```go
// 功能
- 验证器管理
- 代币质押/解质押
- 委托/取消委托
- 验证器奖励分配

// 查看验证器
mychaind query staking validators

// 创建验证器
mychaind tx staking create-validator \
  --amount=1000000stake \
  --pubkey=$(mychaind tendermint show-validator) \
  --moniker="my-validator"
```

### 4. **分配模块 (x/distribution)**
```go
// 功能
- 区块奖励分配
- 交易费分配
- 社区资金池管理

// 验证器和委托人都能获得奖励
```

### 5. **治理模块 (x/gov)**
```go
// 功能
- 提案创建
- 投票机制
- 参数修改
- 链上升级

// 创建提案
mychaind tx gov submit-proposal \
  --title="Increase block size" \
  --description="..." \
  --deposit=1000stake
```

### 6. **铸币模块 (x/mint)**
```go
// 功能
- 通货膨胀控制
- 区块奖励计算
- 自动铸币

// 每个区块自动铸造一定数量代币作为奖励
```

### 7. **惩罚模块 (x/slashing)**
```go
// 功能
- 验证器掉线惩罚
- 双重签名惩罚
- 监狱机制

// 如果验证器作恶，会被扣除质押代币
```

---

## 三、你的项目架构

```
mychain/
├── app/                          # 应用配置
│   ├── app.go                   # 主应用
│   └── app_config.go            # 模块配置
│       └── moduleAccPerms       # 模块权限 ← 你添加了铸币权限
│
├── x/mychain/                    # 你的自定义模块
│   ├── keeper/                  # 业务逻辑
│   │   ├── keeper.go           # Keeper 定义
│   │   ├── msg_server_mint_tokens.go      # 铸币逻辑
│   │   └── msg_server_transfer_tokens.go  # 转账逻辑
│   │
│   ├── types/                   # 类型定义
│   │   ├── expected_keepers.go # 依赖接口
│   │   └── tx.pb.go            # 生成的交易代码
│   │
│   └── module/                  # 模块注册
│       ├── module.go           # 模块实现
│       └── depinject.go        # 依赖注入
│
├── proto/                        # Protobuf 定义
│   └── mychain/mychain/v1/
│       ├── tx.proto            # 交易消息
│       ├── query.proto         # 查询接口
│       └── module.proto        # 模块配置
│
└── cmd/mychaind/                # CLI 命令
    └── main.go
```

---

## 四、代币经济学

### 1. **你的代币系统**

```
┌─────────────────────────────────────────┐
│  代币类型                                │
├─────────────────────────────────────────┤
│  stake  - 用于质押、治理、Gas 费         │
│  token  - 你自定义的代币（可铸造）       │
└─────────────────────────────────────────┘
```

### 2. **代币流转**

```
初始发行
  ↓
Alice 账户: 100000000 stake + 20000 token
  ↓
铸造 1000 token
  ↓
Alice 账户: 100000000 stake + 21000 token
  ↓
转账 500 token 给 Bob
  ↓
Alice: 100000000 stake + 20500 token
Bob:   100000000 stake + 10500 token
```

### 3. **Gas 费机制**

```
交易费 = Gas Used × Gas Price

例如：
- Gas Used: 50000
- Gas Price: 0.001 stake
- 总费用: 50 stake

费用去向：
- 98%: 给区块提议者（验证器）
- 2%:  进入社区资金池
```

---

## 五、安全机制

### 1. **共识安全**
- 需要 >2/3 验证器同意才能确认区块
- 即使 1/3 节点故障或作恶，网络仍安全

### 2. **交易安全**
- 每笔交易都用私钥签名
- 序列号防止重放攻击
- 余额检查防止双花

### 3. **验证器安全**
- 质押代币作为保证金
- 作恶会被 Slash（扣除代币）
- 掉线会被监禁

---

## 六、实际示例：从交易提交到确认

```bash
# 1. 提交交易
$ mychaind tx mychain mint-tokens 1000 alice --from alice

# 内部流程：
# ├─ 创建交易消息
# ├─ 使用 alice 的私钥签名
# ├─ 广播到验证器网络
# └─ 返回交易哈希: ABC123...

# 2. 交易进入内存池
# Validator Node:
#   Mempool: [ABC123... (待处理)]

# 3. 提议者选择（假设是 Validator-1）
# Validator-1:
#   从 Mempool 选择交易
#   打包成 Block #1234
#   广播给其他验证器

# 4. 投票阶段
# Validator-1: Prevote ✓
# Validator-2: Prevote ✓
# Validator-3: Prevote ✓
# → 第一轮通过

# Validator-1: Precommit ✓
# Validator-2: Precommit ✓
# Validator-3: Precommit ✓
# → 第二轮通过

# 5. 区块确认
# Block #1234 写入链上
# 执行交易：
#   - 验证签名 ✓
#   - 铸造 1000 token ✓
#   - 转账到 alice ✓
#   - 扣除 Gas 费 ✓

# 6. 查询确认
$ mychaind query bank balances alice
# balances:
# - amount: "21000"
#   denom: token
```

---

## 七、关键概念对比

| 传统概念 | Cosmos SDK | 说明 |
|---------|-----------|------|
| 矿工 | 验证器 (Validator) | 负责生产区块 |
| 挖矿 | 质押 (Staking) | 通过质押获得验证权 |
| 算力 | 投票权 (Voting Power) | 基于质押代币数量 |
| 挖矿奖励 | 区块奖励 + 交易费 | 按投票权比例分配 |
| PoW | PoS (Proof of Stake) | 权益证明 |

---

## 八、你项目中的关键修复

### 问题
```
Error: module account mychain does not exist
```

### 原因
模块想要铸造代币，但没有 Minter 权限

### 解决方案
在 [app/app_config.go:86](app/app_config.go#L86) 添加：
```go
{
    Account: mychainmoduletypes.ModuleName,
    Permissions: []string{authtypes.Minter}
}
```

这样 mychain 模块就有了铸币权限！

---

## 九、进一步学习

1. **Tendermint 共识算法**
   - 论文：https://arxiv.org/abs/1807.04938
   - 两阶段投票机制详解

2. **ABCI 接口**
   - Application Blockchain Interface
   - 应用层和共识层的桥梁

3. **IBC 协议**
   - Inter-Blockchain Communication
   - 跨链通信

4. **CosmWasm**
   - Cosmos 的智能合约平台
   - 使用 Rust 编写

---

希望这个文档能帮助你理解整个区块链流程！🚀
