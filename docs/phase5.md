# Phase 5 — Native 方法支持

## 背景

Java 标准库中大量方法被声明为 `native`，其实现由底层 C/C++ 代码提供。在 GoJVM 中，我们用 Go 函数来替代这些 native 实现，从而打通 Java 标准库的调用链路。

## 学习收获

- 理解 JNI（Java Native Interface）的工作原理
- 掌握 Java `String` 的内部表示（`char[]` 数组）
- 了解类初始化的触发链条（涉及大量 native 调用）
- 理解 `System.out.println` 的完整调用路径

## Native 方法注册机制

```go
// NativeMethod 是 native 方法的 Go 实现签名
type NativeMethod func(frame *rtda.Frame)

// registry key 格式："类名~方法名~描述符"
var registry = map[string]NativeMethod{}

func Register(className, methodName, descriptor string, method NativeMethod) {
    key := className + "~" + methodName + "~" + descriptor
    registry[key] = method
}

func FindNativeMethod(className, methodName, descriptor string) NativeMethod {
    key := className + "~" + methodName + "~" + descriptor
    if method, ok := registry[key]; ok {
        return method
    }
    // 兜底：返回空实现（对 initIDs 类方法有效）
    if descriptor == "()V" {
        return emptyNativeMethod
    }
    return nil
}
```

## 需要实现的关键 Native 方法

### java/lang/Object

| 方法签名 | 说明 |
|---------|------|
| `getClass()Ljava/lang/Class;` | 返回对象的运行时类 |
| `hashCode()I` | 返回对象哈希值（用地址模拟） |
| `clone()Ljava/lang/Object;` | 浅拷贝对象 |

### java/lang/Class

| 方法签名 | 说明 |
|---------|------|
| `getName0()Ljava/lang/String;` | 返回类名字符串 |
| `isPrimitive()Z` | 是否是原生类型 |
| `isInterface()Z` | 是否是接口 |
| `getSuperclass()Ljava/lang/Class;` | 返回父类 |

### java/lang/System

| 方法签名 | 说明 |
|---------|------|
| `arraycopy(...)V` | 数组拷贝 |
| `currentTimeMillis()J` | 当前时间戳 |
| `identityHashCode(Ljava/lang/Object;)I` | 对象身份 hash |

### java/lang/String

| 方法签名 | 说明 |
|---------|------|
| `intern()Ljava/lang/String;` | 字符串驻留 |

### sun/misc/VM

| 方法签名 | 说明 |
|---------|------|
| `initialize()V` | JVM 初始化（空实现即可） |

## System.out.println 调用链

```
Java 代码:
  System.out.println("Hello")

调用链:
  1. getstatic java/lang/System.out (PrintStream 对象)
  2. ldc "Hello" (String 对象)
  3. invokevirtual java/io/PrintStream.println(String)
     → 查找实际类型的 println 方法
     → 内部调用 write() → native write0()
     → GoJVM 的 native 实现直接调用 fmt.Println()
```

## String 互转工具

```go
// JavaStringToGoString 将 Java String 对象转换为 Go string
func JavaStringToGoString(jStr *heap.Object) string {
    charArr := jStr.GetRefVar("value", "[C")
    chars := charArr.Chars()
    bytes := make([]byte, len(chars))
    for i, ch := range chars {
        bytes[i] = byte(ch)
    }
    return string(bytes)
}

// GoStringToJavaString 将 Go string 转换为 Java String 对象
func GoStringToJavaString(goStr string, loader *heap.ClassLoader) *heap.Object {
    // 创建 char 数组，再创建 String 对象...
}
```

## 代码位置

```
pkg/native/
├── doc.go              — 包文档
├── registry.go         — NativeMethod 注册表
└── java/
    ├── lang/
    │   ├── object.go   — java.lang.Object native 方法
    │   ├── class.go    — java.lang.Class native 方法
    │   ├── string.go   — java.lang.String native 方法
    │   ├── system.go   — java.lang.System native 方法
    │   └── math.go     — java.lang.Math native 方法
    └── io/
        └── file_descriptor.go  — initIDs 空实现
```

## 任务清单

- [ ] 创建 `pkg/native/registry.go`：实现注册机制
- [ ] 在解释器 `invokeNative` 中查找并调用 native 方法
- [ ] 实现 `java.lang.Object` 基础 native 方法
- [ ] 实现 `java.lang.System.arraycopy`
- [ ] 实现 `System.out.println` 的完整调用链（可先用 hack 方式短路）
- [ ] 实现 String 与 Go string 的互转工具函数
