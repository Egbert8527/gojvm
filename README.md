# GoJVM — 基于 Go 实现的 JVM 虚拟机（MVP）

> 一个用于深入理解 JVM 内部原理的教学型 Go 实现，覆盖 Class 文件解析、运行时数据区、字节码解释执行等核心子系统。

## 项目目标

本项目面向希望通过**动手实践**来彻底理解 JVM 工作原理的 Java 工程师。相比阅读规范文档，亲手实现一个 JVM 能带来：

- 对 `.class` 文件格式的深刻认知
- 对运行时数据区（堆、栈、方法区）的直观理解
- 对字节码执行流程的精确把握
- 对类加载、垃圾回收等核心机制的系统性认识

## 技术选型

| 项目 | 选择 |
|------|------|
| 实现语言 | Go 1.24+ |
| 目标规范 | Java SE 8 (JVM Spec 8) |
| 实现方式 | 解释执行（Interpreter） |
| 测试方式 | 运行已编译的 `.class` 文件 |

## 项目结构

```
gojvm/
├── cmd/
│   └── gojvm/          # 主程序入口
├── pkg/
│   ├── classfile/      # Phase 1: Class 文件解析
│   ├── classpath/      # Phase 1: 类路径管理
│   ├── rtda/           # Phase 2: 运行时数据区
│   │   └── heap/       # Phase 3: 堆与对象模型
│   ├── instructions/   # Phase 4: 字节码指令集
│   │   ├── base/       #   指令基础接口
│   │   ├── constants/  #   常量相关指令
│   │   ├── loads/      #   加载指令
│   │   ├── stores/     #   存储指令
│   │   ├── stack/      #   栈操作指令
│   │   ├── math/       #   算术指令
│   │   ├── conversions/#   类型转换指令
│   │   ├── comparisons/#   比较指令
│   │   ├── control/    #   控制转移指令
│   │   ├── references/ #   引用类型指令
│   │   └── extended/   #   扩展指令
│   ├── native/         # Phase 5: native 方法支持
│   ├── interpreter/    # Phase 4: 解释器主循环
│   └── gc/             # Phase 6: 垃圾回收（可选）
├── docs/
│   ├── PLAN.md         # 分阶段开发计划
│   ├── phase1.md       # 阶段 1 详细设计
│   ├── phase2.md       # 阶段 2 详细设计
│   ├── phase3.md       # 阶段 3 详细设计
│   ├── phase4.md       # 阶段 4 详细设计
│   ├── phase5.md       # 阶段 5 详细设计
│   └── phase6.md       # 阶段 6 详细设计
├── test/
│   └── fixtures/       # 测试用 .class 文件
├── go.mod
├── README.md
└── PLAN.md             # 总体计划（快速索引）
```

## 快速开始

```bash
# 克隆并进入项目
git clone https://github.com/hedongyang/gojvm
cd gojvm

# 构建
go build -o bin/gojvm ./cmd/gojvm

# 运行一个 Hello World class（Phase 4 完成后可用）
./bin/gojvm -cp /path/to/rt.jar HelloWorld
```

## 参考资料

- [The Java Virtual Machine Specification (SE 8)](https://docs.oracle.com/javase/specs/jvms/se8/html/)
- 《自己动手写 Java 虚拟机》— 张秀宏
- [Go 语言圣经](https://gopl.io/)

## 开发路线图

详见 [PLAN.md](./PLAN.md)

---

> 本项目为教学目的，不追求生产级性能，重在**清晰展示每个子系统的工作原理**。
