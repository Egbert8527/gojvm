// Package gc 实现 JVM 垃圾回收器（进阶可选，Phase 6）。
//
// 计划实现：
//   - Mark-Sweep（标记清除）基础实现
//   - GC Roots 识别（线程栈引用 + 静态字段引用）
//   - 对象可达性分析
//   - 简单阈值触发策略
package gc
