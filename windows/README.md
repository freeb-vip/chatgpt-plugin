# FSCM GPT 1.3.0 · Windows x64

源码取自 [FSCM 的 frontend/windows](https://github.com/freeb-vip/fscm/tree/2a7b2a8f4a444a2217f45102b1b4cdbaafa8a8e3/frontend/windows)，保留 [MIT 许可](LICENSE)。普通用户直接打开 [FSCM 的连接页面](https://fscm.freeb.vip/user-center?tab=api-tokens&connect=codex)，使用页面当前提供的安装包。

## 在 Windows 上构建

安装 Go 1.25 或兼容版本，在本目录执行以下 PowerShell 命令。

```powershell
go mod download
go mod verify
go test ./...
go vet ./...
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o FSCM-GPT-Setup.exe .
```

运行生成的安装包会为当前用户安装 FSCM GPT，注册 `fscm-gpt://` 协议。验证后重启 Codex。标准测试使用临时目录，不要求生产凭据。非 Windows 构建机可用以下方式验证，Windows 专用测试需复制到 Windows 上运行。

```sh
go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go test -c -o fscm.test.exe .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o FSCM-GPT-Setup.exe .
```

## 连接管理

连接工具为当前 Windows 用户保存一项连接，使用 Windows DPAPI 保护授权。Codex 调用受管配置中的凭据助手进行认证。插件只使用已连接的工具，安装技能不修改授权或审批策略。切换账号或工作空间之前请在原账号断开。卸载或清理本地文件后仍需检查在线授权是否已吊销。
