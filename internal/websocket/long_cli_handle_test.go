package websocket

// npm install -g wscat
// 连接(带token认证) wscat -c "ws://localhost/ws/long_cli_agent?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI"
// 然后发送：
// 注册客户端 {"type":"long_cli_register","data":{"os":"darwin","arch":"arm64","version":"1.0.0"}}
// 输出内容 {"type":"long_cli_output","data":{"content":"hello"}}
// 执行结果 {"type":"long_cli_result","data":{"exit_code":0,"output":"done"}}

// 想看web接收的话
// 连接(带token认证) wscat -c "ws://localhost/ws/long_cli_web?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI"
// 客户端发送[注册客户端]消息 这里会收到: {"type":"long_cli_status","data":{"arch":"arm64","os":"darwin","status":"online","version":"1.0.0"}}
// 客户端ctrl+c断开连接 这里也会收到: {"type":"long_cli_status","data":{"status":"offline"}}

// 前端查询 Agent 状态
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" http://localhost/long_cli/getAgentStatus

// 前端下发命令（Agent 的 wscat 应该收到 long_cli_command 消息）
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" -X POST http://localhost/long_cli/sendCommand -H "Content-Type: application/json" -d '{"command":"ls","args":["-la"]}'

// 前端通知Agent更新
// curl -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsIm5hbWUiOiLpmL_nsbPpvpkiLCJkZXZpY2VfdHlwZSI6IndlYiIsInVzZXJfcGVybWlzc2lvbiI6MiwiaXNzIjoiYXJteWxvbmciLCJleHAiOjE3ODI4MzE5NTUsImlhdCI6MTc4MjIyNzE1NX0.dYvGsmF7Q3SbWrraU6gM-KcM3c4q4eBlEVnyr1JSObI" -X POST http://localhost/long_cli/sendUpdate
