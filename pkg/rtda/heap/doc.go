// Package heap 实现 JVM 的方法区和堆对象模型。
//
// 对应 JVM 规范 §2.5.3（Heap）和 §2.5.4（Method Area）。
//
// Phase 3 核心任务：
//   - Class — 运行时类表示（从 classfile.ClassFile 转换而来）
//   - Method — 方法（含字节码）
//   - Field — 字段（含访问标志和类型）
//   - Object — 堆对象（实例字段存储）
//   - ClassLoader — 类加载器（加载、链接、初始化）
//   - RuntimeConstantPool — 运行时常量池（符号引用解析）
package heap
