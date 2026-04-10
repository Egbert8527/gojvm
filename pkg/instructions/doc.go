// Package instructions 实现 JVM 字节码指令集。
//
// 对应 JVM 规范 §6（The Java Virtual Machine Instruction Set）。
//
// 子包按指令功能分组（与 JVM Spec 对齐）：
//   - base/        — Instruction 接口定义与字节码读取工具
//   - constants/   — 常量入栈指令（nop, aconst_null, iconst_*, ldc, ...）
//   - loads/       — 从局部变量表加载到操作数栈（iload, aload, ...）
//   - stores/      — 从操作数栈存储到局部变量表（istore, astore, ...）
//   - stack/       — 栈操作指令（pop, dup, swap, ...）
//   - math/        — 算术/位运算指令（iadd, isub, iand, ...）
//   - conversions/ — 类型转换指令（i2l, f2d, ...）
//   - comparisons/ — 比较指令（if_icmpeq, iflt, lcmp, ...）
//   - control/     — 控制转移指令（goto, tableswitch, *return, ...）
//   - references/  — 对象/方法相关指令（new, getfield, invokevirtual, ...）
//   - extended/    — 扩展指令（wide, multianewarray, ...）
//
// Phase 4 核心任务：逐步实现以上所有子包中的指令，达到能运行 Hello World 的程度。
package instructions
