# Phase 1 — Class 文件解析

## 背景

`.class` 文件是 Java 编译器的输出，JVM 的一切从读取它开始。本阶段的目标是完整实现一个 `.class` 文件解析器，能够以结构化方式展示任意 `.class` 文件的全部内容。

## 学习收获

- 深入理解 `.class` 文件的魔数、版本号、常量池、字段表、方法表结构
- 掌握大端字节序（Big-Endian）解析
- 了解 14 种常量池类型及其互相引用关系
- 理解 `Code` 属性是方法字节码的容器

## 文件结构（JVM Spec §4.1）

```
ClassFile {
    u4             magic;                    // 0xCAFEBABE
    u2             minor_version;
    u2             major_version;
    u2             constant_pool_count;
    cp_info        constant_pool[constant_pool_count-1];
    u2             access_flags;
    u2             this_class;
    u2             super_class;
    u2             interfaces_count;
    u2             interfaces[interfaces_count];
    u2             fields_count;
    field_info     fields[fields_count];
    u2             methods_count;
    method_info    methods[methods_count];
    u2             attributes_count;
    attribute_info attributes[attributes_count];
}
```

## 常量池类型速查

| Tag | 类型 | 描述 |
|-----|------|------|
| 1 | CONSTANT_Utf8 | UTF-8 编码字符串 |
| 3 | CONSTANT_Integer | int 字面量 |
| 4 | CONSTANT_Float | float 字面量 |
| 5 | CONSTANT_Long | long 字面量（占 2 个槽） |
| 6 | CONSTANT_Double | double 字面量（占 2 个槽） |
| 7 | CONSTANT_Class | 类/接口符号引用 |
| 8 | CONSTANT_String | String 字面量 |
| 9 | CONSTANT_Fieldref | 字段符号引用 |
| 10 | CONSTANT_Methodref | 方法符号引用 |
| 11 | CONSTANT_InterfaceMethodref | 接口方法符号引用 |
| 12 | CONSTANT_NameAndType | 名称和描述符 |
| 15 | CONSTANT_MethodHandle | 方法句柄 |
| 16 | CONSTANT_MethodType | 方法类型 |
| 18 | CONSTANT_InvokeDynamic | 动态调用点 |

## 代码位置

```
pkg/classfile/
├── doc.go              — 包文档
├── class_file.go       — ClassFile 顶层结构
├── class_reader.go     — 大端字节流读取器
├── constant_pool.go    — 常量池 + 14 种常量类型
├── member_info.go      — FieldInfo / MethodInfo 共用结构
└── attribute_info.go   — 各种属性（Code, LineNumberTable 等）

pkg/classpath/
├── doc.go              — 包文档
├── classpath.go        — Classpath 顶层（bootstrap/ext/user 三段）
└── entry.go            — DirEntry / ZipEntry / CompositeEntry / WildcardEntry
```

## 任务清单

- [ ] 完善 `ConstantPool` 中各类型的 `String()` 方法，便于调试打印
- [ ] 在 `cmd/gojvm/main.go` 中集成类路径 + classfile 解析，打印类结构
- [ ] 添加 access_flags 解码（`public`, `final`, `abstract` 等）
- [ ] 编写单元测试：用 `javac HelloWorld.java` 生成的 `.class` 验证解析结果
- [ ] 可选：实现 `javap -verbose` 风格的输出格式

## 调试命令

```bash
# 编译测试用 Java 文件
javac test/fixtures/HelloWorld.java -d test/fixtures/

# 查看标准 javap 输出作为参照
javap -verbose test/fixtures/HelloWorld.class

# 用 GoJVM 解析（Phase 1 完成后可用）
go run ./cmd/gojvm -verbose test/fixtures/HelloWorld
```

## 参考链接

- [JVM Spec §4 — The class File Format](https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html)
