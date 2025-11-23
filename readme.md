# MyChain - 基于 Cosmos SDK 的区块链

这是一个使用 Cosmos SDK 开发的区块链项目，实现了代币铸造、转账、账户管理等核心功能。

**mychain** is a blockchain built using Cosmos SDK and Tendermint and created with [Ignite CLI](https://ignite.com/cli).

## 功能特性

### 1. 代币生产（铸造）
- 支持铸造新的代币
- 铸币者可以指定接收者和数量
- 使用模块账户进行代币铸造

### 2. 用户账户管理
- 创建新用户账户
- 查看账户信息和余额
- 管理多个账户

### 3. 代币转账
- 账户间转账功能
- 支持指定转账数量
- 自动验证账户余额

### 4. 验证器（矿工）
- Cosmos SDK 的 Tendermint 共识机制
- 支持多验证器网络
- PoS 权益证明机制

### 5. 区块链浏览器
- 查看当前区块高度
- 浏览最新区块信息
- 查看交易记录
- 实时更新网络状态

## 快速开始

### 启动区块链

```bash
cd mychain
ignite chain serve
```

`serve` command installs dependencies, builds, initializes, and starts your blockchain in development.

该命令会：
- 编译区块链代码
- 初始化节点
- 创建验证器
- 启动区块链网络
- 启动 REST API 服务器（端口 1317）
- 启动 RPC 服务器（端口 26657）

## 使用指南

### 1. 创建账户

```bash
# 创建新账户
mychaind keys add alice
mychaind keys add bob

# 查看所有账户
mychaind keys list

# 查看账户余额
mychaind query bank balances $(mychaind keys show alice -a)
```

### 2. 铸造代币

```bash
# 铸造 1000 个代币到 alice 账户
mychaind tx mychain mint-tokens 1000 $(mychaind keys show alice -a) --from alice --chain-id mychain

# 查看余额确认
mychaind query bank balances $(mychaind keys show alice -a)
```

### 3. 转账代币

```bash
# 从 alice 转账 100 个代币到 bob
mychaind tx mychain transfer-tokens 100 $(mychaind keys show bob -a) --from alice --chain-id mychain

# 查看接收者余额
mychaind query bank balances $(mychaind keys show bob -a)
```

### 4. 使用区块链浏览器

在浏览器中打开 `blockchain-explorer.html` 文件：

```bash
open blockchain-explorer.html
```

浏览器功能：
- 实时显示当前区块高度
- 查看最新 10 个区块
- 显示每个区块的交易数量
- 提供代币铸造和转账的命令提示
- 自动每 10 秒刷新区块信息

## API 端点

### REST API（端口 1317）

```bash
# 查询账户余额
curl http://localhost:1317/cosmos/bank/v1beta1/balances/{address}

# 查询区块信息
curl http://localhost:1317/cosmos/base/tendermint/v1beta1/blocks/latest

# 查询验证器
curl http://localhost:1317/cosmos/staking/v1beta1/validators
```

### RPC API（端口 26657）

```bash
# 查询节点状态
curl http://localhost:26657/status

# 查询特定区块
curl http://localhost:26657/block?height=100

# 查询区块链信息
curl http://localhost:26657/blockchain
```

### Configure

Your blockchain in development can be configured with `config.yml`. To learn more, see the [Ignite CLI docs](https://docs.ignite.com).

### Web Frontend

The project includes a simple blockchain explorer at `blockchain-explorer.html`.

## Release
To release a new version of your blockchain, create and push a new tag with `v` prefix. A new draft release with the configured targets will be created.

```
git tag v0.1
git push origin v0.1
```

After a draft release is created, make your final changes from the release page and publish it.

### Install
To install the latest version of your blockchain node's binary, execute the following command on your machine:

```
curl https://get.ignite.com/username/mychain@latest! | sudo bash
```
`username/mychain` should match the `username` and `repo_name` of the Github repository to which the source code was pushed. Learn more about [the install process](https://github.com/ignite/installer).

## Learn more

- [Ignite CLI](https://ignite.com/cli)
- [Tutorials](https://docs.ignite.com/guide)
- [Ignite CLI docs](https://docs.ignite.com)
- [Cosmos SDK docs](https://docs.cosmos.network)
- [Developer Chat](https://discord.com/invite/ignitecli)
