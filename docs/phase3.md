# Phase 3 — 堆与对象模型

## 背景

本阶段是整个 JVM 实现中最复杂的一环。我们需要将 Phase 1 解析出的 `ClassFile` 转换为可在运行时使用的 `Class` 对象，并实现类加载的三个阶段：**加载 → 链接 → 初始化**。

## 学习收获

- 深入理解 Java 类加载的双亲委派模型
- 理解运行时常量池与 Class 文件常量池的区别（符号引用 vs 直接引用）
- 掌握 Java 对象的内存表示（实例字段布局）
- 理解 `<init>` 和 `<clinit>` 方法的触发时机

## 类加载三阶段

```
加载（Loading）
  └── 通过类名从 classpath 读取字节码，生成 ClassFile
       └── 转换为运行时 Class 对象，放入方法区

链接（Linking）
  ├── 验证（Verification）— 确保字节码合法（MVP 可简化跳过）
  ├── 准备（Preparation）— 为静态字段分配内存，赋默认值（0/null）
  └── 解析（Resolution）— 将常量池中符号引用替换为直接引用

初始化（Initialization）
  └── 执行 <clinit> 方法（如果存在）
```

## 核心数据结构

```go
// Class 是类在运行时的表示（对应方法区中的类元数据）
type Class struct {
    AccessFlags       uint16
    Name              string          // 全限定名，如 "java/lang/Object"
    SuperClassName    string
    InterfaceNames    []string
    ConstantPool      *RuntimeConstantPool
    Fields            []*Field
    Methods           []*Method
    Loader            *ClassLoader
    SuperClass        *Class          // 解析后填充
    Interfaces        []*Class        // 解析后填充
    InstanceSlotCount uint            // 实例字段槽位数（含继承）
    StaticSlotCount   uint            // 静态字段槽位数
    StaticVars        Slots           // 静态字段值
    InitStarted       bool            // 是否已开始初始化
}

// Object 是堆上的 Java 对象
type Object struct {
    class  *Class
    fields Slots    // 实例字段值（含继承字段）
}

// Method 是方法的运行时表示
type Method struct {
    ClassMember
    MaxStack  uint
    MaxLocals uint
    Code      []byte
}
```

## 代码位置

```
pkg/rtda/heap/
├── doc.go                  — 包文档
├── class.go                — Class 运行时类表示
├── class_member.go         — Field / Method 的公共基类
├── field.go                — 字段（访问标志、槽位索引）
├── method.go               — 方法（含字节码）
├── object.go               — 堆对象（实例字段）
├── class_loader.go         — 类加载器
├── runtime_constant_pool.go — 运行时常量池
└── slots.go                — Slots 类型（字段值存储）
```

## 任务清单

- [ ] 创建 `class.go`：实现 `Class` 结构体及从 `classfile.ClassFile` 的转换
- [ ] 创建 `class_loader.go`：实现加载/链接/初始化三阶段
- [ ] 创建 `object.go`：实现 `Object` 堆对象
- [ ] 创建 `runtime_constant_pool.go`：符号引用解析
- [ ] 实现数组类（`[I`、`[Ljava/lang/String;` 等）
- [ ] 接入 Phase 2 的 `Frame`：将 `ref interface{}` 替换为 `*Object`
- [ ] 实现 `ClassLoader.LoadClass`：支持 bootstrap 类（`java/lang/Object` 等）

## 类层次示意

```
java/lang/Object  ←─────────────────┐
    ↑                                │ SuperClass 引用
java/lang/Number  ←──────────┐      │
    ↑                         │      │
java/lang/Integer             │      │
    (Class)                   │      │
    ├── Fields: [value]       │      │
    ├── Methods: [intValue..] │      │
    ├── SuperClass ───────────┘      │
    └── Interfaces: [Comparable]     │
         (Class)                     │
         └── SuperClass ─────────────┘
```

## 参考链接

- [JVM Spec §5 — Loading, Linking, and Initializing](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-5.html)
