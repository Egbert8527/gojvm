# GoJVM 开发计划

> 本文档描述从零实现一个 JVM MVP 版本的完整路线图，共分 6 个阶段。每个阶段均有明确的交付目标和可验证的里程碑。

---

## 总览

```
Phase 1  ──►  Phase 2  ──►  Phase 3  ──►  Phase 4  ──►  Phase 5  ──►  Phase 6
Class文件     运行时           堆与            字节码          Native         垃圾
解析          数据区           对象模型         解释执行         方法            回收
(classfile)  (rtda)          (heap)          (interpreter)   (native)       (gc)
```

| 阶段 | 名称 | 核心目标 | 预估工作量 |
|------|------|---------|-----------|
| Phase 1 | Class 文件解析 | 读取并解析 `.class` 文件结构 | ~3天 |
| Phase 2 | 运行时数据区 | 实现线程、栈帧、操作数栈、局部变量表 | ~3天 |
| Phase 3 | 堆与对象模型 | 类加载、对象分配、字段访问 | ~5天 |
| Phase 4 | 字节码解释执行 | 实现 200+ 条指令，跑通 Hello World | ~7天 |
| Phase 5 | Native 方法 | 支持关键 native 方法，打通标准库 | ~5天 |
| Phase 6 | 垃圾回收 | 实现 Mark-Sweep GC（可选进阶） | ~5天 |

---

## Phase 1 — Class 文件解析

### 目标
能够完整读取任意 `.class` 文件，并以结构化方式输出其内容（类似 `javap -verbose`）。

### 涉及模块
- `pkg/classfile/` — Class 文件核心解析
- `pkg/classpath/` — 类路径管理（本地目录、JAR、`rt.jar`）
- `cmd/gojvm/` — CLI 入口

### 核心数据结构

```
ClassFile
├── magic / minor_version / major_version
├── constant_pool[]        // 常量池（14种常量类型）
├── access_flags
├── this_class / super_class
├── interfaces[]
├── fields[]               // FieldInfo
├── methods[]              // MethodInfo（含 Code 属性）
└── attributes[]           // SourceFile, LineNumberTable 等
```

### 关键任务

- [ ] 实现 `ClassReader` — 大端字节流读取器（`u1/u2/u4` 读取）
- [ ] 解析常量池 14 种常量类型（`CONSTANT_Utf8`, `CONSTANT_Class`, `CONSTANT_Methodref` 等）
- [ ] 解析字段、方法、属性表
- [ ] 实现 `Code` 属性解析（字节码 + 异常表 + 行号表）
- [ ] 实现类路径搜索（支持 `-cp` 参数、通配符）
- [ ] CLI: `gojvm -cp . HelloWorld` 能打印类信息

### 里程碑验收
```bash
# 运行后输出 HelloWorld.class 的完整结构信息
go run ./cmd/gojvm -verbose HelloWorld
```

### 参考规范
- JVM Spec §4: The class File Format
- [Class 文件结构速查](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html)

---

## Phase 2 — 运行时数据区（RTDA）

### 目标
建立 JVM 运行时内存模型，能够表示线程执行状态（不含真正的对象/类）。

### 涉及模块
- `pkg/rtda/` — 运行时数据区核心

### 核心数据结构

```
JVM Runtime Data Areas
├── Thread
│   └── Stack (JVM Stack)
│       └── Frame[]
│           ├── LocalVars      // 局部变量表
│           ├── OperandStack   // 操作数栈
│           └── *Method        // 当前执行的方法（Phase 3 补充）
├── Heap (Phase 3 实现)
└── MethodArea (Phase 3 实现)
```

### 关键任务

- [ ] 实现 `Slot` — 统一槽位类型（可存 int/float/ref，long/double 占 2 槽）
- [ ] 实现 `LocalVars` — 局部变量表（按索引读写）
- [ ] 实现 `OperandStack` — 操作数栈（push/pop 各类型）
- [ ] 实现 `Frame` — 栈帧（含局部变量表 + 操作数栈 + 方法引用）
- [ ] 实现 `Stack` — JVM 线程栈（push/pop Frame，检测栈溢出）
- [ ] 实现 `Thread` — 线程（含 PC 寄存器 + JVM Stack）

### 里程碑验收
能通过单元测试验证：
- 局部变量表的 int/long/float/double/ref 读写正确
- 操作数栈的 push/pop 行为正确
- 栈帧正确入栈出栈

---

## Phase 3 — 堆与对象模型

### 目标
实现类加载器和基本对象模型，能够加载类、分配对象、访问字段。

### 涉及模块
- `pkg/rtda/heap/` — 堆上对象模型与方法区

### 核心数据结构

```
MethodArea (运行时常量池 + 类元数据)
├── Class (运行时类表示)
│   ├── Fields / Methods
│   ├── SuperClass / Interfaces
│   ├── StaticVars          // 静态字段值
│   └── ConstantPool        // 运行时常量池
├── Field
├── Method (含字节码)
└── Object (堆对象)
    ├── class *Class
    └── fields Slots        // 实例字段值
```

### 关键任务

- [ ] 设计 `Class` 运行时表示（从 `classfile.ClassFile` 转换）
- [ ] 实现 `Method`（含字节码、最大栈深度、局部变量表大小）
- [ ] 实现 `Field`（含类型描述符、访问标志）
- [ ] 实现 `ClassLoader` — 类加载器（加载、链接、初始化三阶段）
- [ ] 实现 `Object` — 堆对象（实例字段存储）
- [ ] 实现数组对象（`Object[]`、`int[]` 等原生数组）
- [ ] 实现运行时常量池（符号引用 → 直接引用的解析）
- [ ] 静态字段初始化（`<clinit>` 调用）

### 里程碑验收
能成功加载 `HelloWorld.class` 并找到 `main` 方法的字节码。

---

## Phase 4 — 字节码解释执行

### 目标
实现 JVM 解释器主循环，支持足够的指令集以运行 Hello World 及基础算术/控制流程序。

### 涉及模块
- `pkg/interpreter/` — 解释器主循环（Fetch-Decode-Execute）
- `pkg/instructions/` — 200+ 条字节码指令实现

### 指令集覆盖计划

| 类别 | 典型指令 | 子包 |
|------|---------|------|
| 常量 | `nop`, `aconst_null`, `iconst_*`, `ldc` | `constants/` |
| 加载 | `iload`, `lload`, `aload`, `*load_*` | `loads/` |
| 存储 | `istore`, `lstore`, `astore`, `*store_*` | `stores/` |
| 栈操作 | `pop`, `dup`, `swap` | `stack/` |
| 算术 | `iadd`, `isub`, `imul`, `idiv`, `irem`, `ineg` | `math/` |
| 类型转换 | `i2l`, `i2f`, `l2i`, `f2d` 等 | `conversions/` |
| 比较 | `if_icmpeq`, `iflt`, `lcmp` 等 | `comparisons/` |
| 控制转移 | `goto`, `tableswitch`, `lookupswitch`, `return` 系列 | `control/` |
| 引用 | `new`, `getfield`, `putfield`, `invokevirtual`, `invokespecial`, `invokestatic` | `references/` |
| 扩展 | `wide`, `multianewarray` | `extended/` |

### 关键任务

- [ ] 定义 `Instruction` 接口（`FetchOperands(reader)` + `Execute(frame)`）
- [ ] 实现指令解码表（`opcode → Instruction`）
- [ ] 实现解释器主循环：`PC → 取指 → 解码 → 执行 → 循环`
- [ ] 实现方法调用指令（`invokestatic` → `invokespecial` → `invokevirtual`）
- [ ] 实现 `return` 系列指令（处理返回值）
- [ ] 实现异常处理基础（`athrow`）
- [ ] 实现 `new` / `newarray` / `anewarray`
- [ ] 实现 `getstatic` / `putstatic` / `getfield` / `putfield`

### 里程碑验收
```bash
# 能成功运行并输出
go run ./cmd/gojvm -cp . HelloWorld
# 输出: Hello, World!
```

---

## Phase 5 — Native 方法支持

### 目标
支持 Java 标准库中关键的 native 方法，使得 `System.out.println` 等常用 API 可以正常工作。

### 涉及模块
- `pkg/native/` — native 方法注册与调用

### 需要支持的关键 Native 方法

| 类 | 方法 | 说明 |
|----|------|------|
| `java/lang/Object` | `getClass()`, `hashCode()`, `clone()` | 基础对象方法 |
| `java/lang/Class` | `getName()`, `isPrimitive()`, `isInterface()` | 类反射基础 |
| `java/lang/System` | `arraycopy()`, `currentTimeMillis()` | 系统方法 |
| `java/lang/String` | `intern()` | 字符串驻留 |
| `java/lang/Math` | `abs()`, `sqrt()` 等 | 数学函数 |
| `java/io/FileDescriptor` | `initIDs()` | I/O 初始化 |
| `sun/misc/VM` | `initialize()` | JVM 初始化 |

### 关键任务

- [ ] 设计 native 方法注册机制（`registry map[key]NativeMethod`）
- [ ] 实现 `java.lang.Object` 基础 native 方法
- [ ] 实现 `java.lang.System.out` 的 `PrintStream` 输出链路
- [ ] 实现 `java.lang.String` 与 Go `string` 的互转
- [ ] 支持 `System.arraycopy`
- [ ] 实现 `<clinit>` 自动触发（类初始化）

### 里程碑验收
```bash
# 以下 Java 程序能正确执行
public class Test {
    public static void main(String[] args) {
        System.out.println("Hello, " + args[0] + "!");
        System.out.println(Math.max(3, 5));
    }
}
```

---

## Phase 6 — 垃圾回收（进阶可选）

### 目标
为堆实现基础的 Mark-Sweep 垃圾回收器，理解 GC 的核心原理。

### 涉及模块
- `pkg/gc/` — 垃圾回收器

### 算法选型
- **第一版**: 引用计数（最简单，有循环引用问题）
- **第二版**: Mark-Sweep（标记清除，理解 GC Roots）
- **进阶**: 标记-整理 / 分代收集（概念演示）

### 关键任务

- [ ] 定义 GC Roots（线程栈中的引用 + 静态字段引用）
- [ ] 实现对象可达性分析（深度优先标记）
- [ ] 实现 Sweep 阶段（回收未标记对象）
- [ ] 在堆分配时触发 GC（简单阈值策略）
- [ ] 添加 GC 日志（`-verbose:gc`）

### 里程碑验收
- 分配大量对象后，GC 能正确回收不可达对象
- 无内存泄漏（通过 Go 的 `pprof` 验证）

---

## 跨阶段约定

### 代码规范
- 每个包含一个 `doc.go` 说明包的职责
- 错误处理统一使用 Go 风格（返回 error，不 panic）
- 关键数据结构需要 `String()` 方法便于调试

### 测试策略
- Phase 1-2：单元测试（`*_test.go`）
- Phase 3-6：集成测试（编译真实 Java 源码，用 `javac` 生成 `.class`）

### 调试辅助
```bash
# 打印解释执行过程（每条指令）
go run ./cmd/gojvm -verbose:exec HelloWorld

# 打印类加载过程  
go run ./cmd/gojvm -verbose:class HelloWorld
```

---

## 参考资源

| 资源 | 说明 |
|------|------|
| [JVM Spec SE 8](https://docs.oracle.com/javase/specs/jvms/se8/html/) | 官方规范，最权威 |
| 《自己动手写 Java 虚拟机》| 中文参考书，本项目灵感来源 |
| [OpenJDK 源码](https://github.com/openjdk/jdk) | 参考真实实现 |
| [ASM 字节码工具](https://asm.ow2.io/) | 字节码分析辅助 |
