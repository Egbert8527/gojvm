// Package native 管理 JVM native 方法的注册与调用。
//
// Phase 5 核心任务：
//   - 定义 NativeMethod 函数类型
//   - 实现注册表（registry map）
//   - 实现 java.lang.Object / java.lang.System / java.lang.String 等关键 native 方法
package native
