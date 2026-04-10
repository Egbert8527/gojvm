# Phase 4 — 字节码解释执行

## 背景

本阶段是项目最令人兴奋的部分——让 JVM 真正"跑起来"。我们实现解释器主循环和约 200 条 JVM 指令，最终目标是能成功执行 `HelloWorld.class`。

## 学习收获

- 深入理解 JVM 指令集的设计哲学（基于栈的虚拟机）
- 掌握方法调用（invoke）的完整流程（查找 → 创建栈帧 → 执行）
- 理解静态分派 vs 动态分派（`invokestatic` vs `invokevirtual`）
- 掌握异常处理机制的底层实现

## 解释器主循环（Fetch-Decode-Execute）

```
loop:
  1. Fetch:   从当前帧的 nextPC 读取 opcode
  2. Decode:  根据 opcode 查找对应的 Instruction
  3. FetchOperands: 指令从字节码流中读取操作数，PC 前进
  4. Execute: 指令在当前栈帧上执行
  5. goto loop（直到栈空）
```

```go
func loop(thread *rtda.Thread, bytecode []byte) {
    reader := &base.BytecodeReader{}
    for {
        frame := thread.CurrentFrame()
        pc := frame.NextPC()
        thread.SetPC(pc)

        reader.Reset(bytecode, pc)
        opcode := reader.ReadUint8()
        inst := factory.NewInstruction(opcode)
        inst.FetchOperands(reader)
        frame.SetNextPC(reader.PC())

        inst.Execute(frame)

        if thread.IsStackEmpty() {
            break
        }
    }
}
```

## 指令集实现优先级

### 第一批（最基础，先实现）

```
nop            (0x00)  — 无操作
iconst_*       (0x02-0x08)  — int 常量入栈
iload_*        (0x1a-0x1d)  — int 局部变量加载
istore_*       (0x3b-0x3e)  — int 局部变量存储
iadd/isub/imul (0x60/0x64/0x68)  — int 算术
ireturn/return (0xac/0xb1)  — 方法返回
getstatic      (0xb2)  — 获取静态字段
invokestatic   (0xb8)  — 调用静态方法
```

### 第二批（控制流）

```
if_icmpeq/ne/lt/ge/gt/le  (0x9f-0xa4)  — int 比较跳转
iflt/le/gt/ge/eq/ne        (0x9b-0xa0)  — 与零比较跳转
goto           (0xa7)  — 无条件跳转
tableswitch    (0xaa)  — 稠密 switch
lookupswitch   (0xab)  — 稀疏 switch
```

### 第三批（对象相关）

```
new            (0xbb)  — 创建对象
dup            (0x59)  — 复制栈顶
putfield       (0xb5)  — 设置实例字段
getfield       (0xb4)  — 获取实例字段
invokespecial  (0xb7)  — 调用 <init> / super 方法
invokevirtual  (0xb6)  — 虚方法调用
```

### 第四批（数组 + 类型）

```
newarray       (0xbc)  — 创建原生类型数组
anewarray      (0xbd)  — 创建引用类型数组
arraylength    (0xbe)  — 数组长度
*aload/*astore (0x2e-0x35/0x4f-0x56)  — 数组元素读写
checkcast      (0xc0)  — 类型检查
instanceof     (0xc1)  — 类型判断
```

## 方法调用流程

```
invokevirtual #2  // #2 = java/io/PrintStream.println:(Ljava/lang/String;)V

1. 从运行时常量池解析 #2 → MethodRef → 找到 Method 对象
2. 从操作数栈弹出参数（包括 this）
3. 虚方法查找（从对象的实际类型开始向上查找）
4. 创建新 Frame（maxLocals, maxStack 来自 Method.Code 属性）
5. 将参数设置到新 Frame 的 LocalVars[0..n]
6. 将新 Frame 压入线程栈
7. 下一次循环从新 Frame 的 PC=0 开始执行
```

## 代码位置

```
pkg/interpreter/
└── interpreter.go      — Interpret() 主入口 + 解释器循环

pkg/instructions/
├── base/
│   ├── instruction.go  — Instruction 接口 + 基类
│   └── bytecode_reader.go — 字节码流读取器
├── constants/          — nop, aconst_null, iconst_*, bipush, ldc ...
├── loads/              — iload, lload, aload, *load_* ...
├── stores/             — istore, lstore, astore, *store_* ...
├── stack/              — pop, pop2, dup, dup2, swap ...
├── math/               — iadd, isub, imul, idiv, irem, ineg, ishl ...
├── conversions/        — i2b, i2c, i2s, i2l, i2f, i2d, l2i ...
├── comparisons/        — lcmp, fcmpl, dcmpl, if*, if_icmp*, if_acmp* ...
├── control/            — goto, tableswitch, lookupswitch, *return ...
├── references/         — getstatic, putstatic, getfield, putfield,
│                         new, newarray, anewarray, arraylength,
│                         invokestatic, invokespecial, invokevirtual,
│                         invokeinterface, athrow, checkcast, instanceof
└── extended/           — wide, multianewarray, if_null, if_nonnull, goto_w
```

## 里程碑验收

```bash
# 编译 HelloWorld.java
javac -source 8 -target 8 test/fixtures/HelloWorld.java -d test/fixtures/

# 用 GoJVM 执行
go run ./cmd/gojvm -cp test/fixtures HelloWorld
# 期望输出: Hello, World!
```

## 参考链接

- [JVM Spec §6 — Instruction Set](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-6.html)
- [Java Bytecode 指令速查表](https://en.wikipedia.org/wiki/List_of_Java_bytecode_instructions)
