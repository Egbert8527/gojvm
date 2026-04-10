// Package interpreter 实现 JVM 解释器的主执行循环（Fetch-Decode-Execute）。
//
// Phase 4 核心任务：
//   - 实现 interpret() 主循环
//   - 实现指令解码（opcode → Instruction）
//   - 管理栈帧生命周期（方法调用 / 返回）
package interpreter
