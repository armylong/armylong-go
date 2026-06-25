package websocket

// npm install -g wscat
// 连接Agent（连接即注册，os/arch/version通过query参数传入）
// wscat -c "ws://localhost/ws/long_cli_agent?os=darwin&arch=arm64&version=1.0.0&token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI&os=darwin&arch=arm64&version=1.0.0"
// 然后发送：
// 输出内容 {"type":"long_cli_output","data":{"content":"hello"}}
// 执行结果 {"type":"long_cli_result","data":{"exit_code":0,"output":"done"}}

// 想看web接收的话
// 连接(带token认证) wscat -c "ws://localhost/ws/long_cli_web?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI"
// Agent连接时 这里会收到: {"type":"long_cli_status","data":{"arch":"arm64","os":"darwin","status":"online","version":"1.0.0"}}
// Agent断开时 这里也会收到: {"type":"long_cli_status","data":{"status":"offline"}}

// 前端查询 Agent 状态
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" http://localhost/long_cli/getAgentStatus

// 前端下发命令（Agent 的 wscat 应该收到 long_cli_command 消息）
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" -X POST http://localhost/long_cli/sendCommand -H "Content-Type: application/json" -d '{"command":"ls","args":["-la"]}'

// 前端通知Agent更新
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" -X POST http://localhost/long_cli/sendUpdate

// version从哪取
// go build -ldflags "-X main.version=$(git describe --tags)" -o agent
// package main
// 编译时通过 -ldflags 注入，未注入时默认 "dev"
// var version = "dev"
// fmt.Println("版本:", version)

// 手动启动long-cli
// ./long-cli -token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI
