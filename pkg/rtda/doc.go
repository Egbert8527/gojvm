// Package rtda 实现 JVM 运行时数据区（Runtime Data Areas）。
//
// 对应 JVM 规范 §2.5（Run-Time Data Areas）。
//
// 子包说明：
//   - rtda（本包）：线程、JVM 栈、栈帧、局部变量表、操作数栈
//   - rtda/heap：方法区、堆对象、类表示、类加载器（Phase 3 实现）
//
// Phase 2 核心任务：
//   - Slot — 统一槽位（可存储 int/float/ref，long/double 占两槽）
//   - LocalVars — 局部变量表
//   - OperandStack — 操作数栈
//   - Frame — 栈帧
//   - Stack — JVM 线程栈
//   - Thread — 线程（含 PC 寄存器）
package rtda
