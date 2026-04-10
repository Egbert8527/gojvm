// Package classfile 负责解析 Java .class 文件。
//
// 对应 JVM 规范 §4（The class File Format）。
// 解析结果为 ClassFile 结构体，包含常量池、字段、方法、属性等完整信息。
//
// Phase 1 核心任务：
//   - 实现字节流读取器 ClassReader
//   - 解析常量池 14 种常量类型
//   - 解析 FieldInfo / MethodInfo / AttributeInfo
//   - 解析 Code 属性（字节码 + 异常表 + 行号表）
package classfile
