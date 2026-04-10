# Phase 2 — 运行时数据区（RTDA）

## 背景

JVM 规范定义了若干运行时数据区域，用于在程序执行期间存储数据。本阶段构建 JVM 执行状态的内存模型，但**不涉及真正的对象和类**——那是 Phase 3 的内容。

## 学习收获

- 理解 JVM 栈帧的完整结构
- 掌握局部变量表的槽位设计（long/double 双槽）
- 理解操作数栈作为表达式求值计算机的工作方式
- 了解程序计数器（PC）在解释执行中的作用

## 运行时数据区速览（JVM Spec §2.5）

```
┌─────────────────────────────────────────┐
│              JVM 运行时数据区              │
│                                         │
│  ┌──────────┐  ┌──────────────────────┐ │
│  │ 方法区    │  │   堆（Heap）          │ │
│  │ (Phase3) │  │   (Phase3)           │ │
│  └──────────┘  └──────────────────────┘ │
│                                         │
│  ┌──────────────────────────────────┐   │
│  │ 线程（Thread）                    │   │
│  │  ┌────────┐  ┌────────────────┐  │   │
│  │  │ PC寄存器│  │   JVM 栈       │  │   │
│  │  └────────┘  │ ┌────────────┐ │  │   │
│  │              │ │  Frame N   │ │  │   │
│  │              │ ├────────────┤ │  │   │
│  │              │ │  Frame N-1 │ │  │   │
│  │              │ ├────────────┤ │  │   │
│  │              │ │  Frame 1   │ │  │   │
│  │              │ └────────────┘ │  │   │
│  │              └────────────────┘  │   │
│  └──────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

## 栈帧内部结构

```
Frame
├── LocalVars（局部变量表）
│   ├── Slot[0]  ← this（实例方法）或 args[0]（静态方法）
│   ├── Slot[1]
│   ├── ...
│   └── Slot[maxLocals-1]
│
├── OperandStack（操作数栈）
│   ├── 栈顶 → slot[size-1]
│   ├── ...
│   └── 栈底 → slot[0]
│
├── Thread*（所属线程引用）
└── nextPC（下一条指令地址）
```

## Slot 类型映射

| Java 类型 | 占用 Slot 数 | 存储方式 |
|-----------|-------------|---------|
| boolean / byte / char / short / int | 1 | `num int32` |
| float | 1 | `num int32`（float32 bits 重解释） |
| long | 2 | `num int32` × 2（高位在低索引） |
| double | 2 | `num int32` × 2（float64 bits 重解释） |
| reference | 1 | `ref interface{}` |
| returnAddress | 1 | `num int32` |

## 代码位置

```
pkg/rtda/
├── doc.go              — 包文档
├── thread.go           — Thread（含 PC + JVM Stack）
├── frame.go            — Frame（含 LocalVars + OperandStack）
├── local_vars.go       — LocalVars（按类型读写）
└── operand_stack.go    — OperandStack（push/pop 各类型）
```

## 任务清单

- [ ] 为 `LocalVars` 补充单元测试（各类型读写）
- [ ] 为 `OperandStack` 补充单元测试
- [ ] 验证 long/double 双槽存储的字节序正确性
- [ ] Phase 3 接入后：将 `ref interface{}` 替换为 `*heap.Object`

## 参考链接

- [JVM Spec §2.5 — Run-Time Data Areas](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-2.html#jvms-2.5)
- [JVM Spec §2.6 — Frames](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-2.html#jvms-2.6)
