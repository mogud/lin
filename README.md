# lin

---

## 0. 目录

<!--- TOC --->

* [1. 词法](#1-词法)
  * [1.1 ASCII 符号使用总览](#11-ascii-符号使用总览)
    * [1.2.1 标识符 Identifier](#121-标识符-identifier)
    * [1.2.2 运算符 Operator](#122-运算符-operator)
    * [1.2.3 内置符号 KeyMark](#123-内置符号-key-mark)
    * [1.2.4 整数 Integer](#124-整数-integer)
    * [1.2.5 浮点 Float](#125-浮点-float)
    * [1.2.6 字符 Character](#126-字符-character)
    * [1.2.7 字符串 String](#127-字符串-string)
* [2. 类型 Types](#2-类型-types)
* [3. 表达式 Expressions](#3-表达式-expressions)
* [4. 声明 Declarations](#4-声明-declarations)
* [5. 注解 Annotations](#5-注解-annotations)
* [6. 模式 Patterns](#6-模式-patterns)
* [7. 泛型 Generics](#7-泛型-generics)
* [8. 宏 Macros](#8-宏-macros)

<!--- TOC END --->

## 1. 词法

### 1.1 ASCII 符号使用总览

|    符号    |                  英文名称                  | 十进制 | 十六进制 | 运算符 | 定界符 | 分割符 |          使用情况          |
|:--------:|:--------------------------------------:|:---:|:----:|:---:|:---:|:---:|:----------------------:|
|   `!`    |            Exclamation mark            | 33  |  21  |  ✓  |     |     |          	逻辑非          |
|   `"`    |    Double quotes (or speech marks)     | 34  |  22  |     |  ✓  |     |          	字符串          |
|   `#`    |              Number sign               | 35  |  23  |     |     |     |    	字符串转义、内插字符数量控制     |
|   `$`    |                 Dollar                 | 36  |  24  |     |     |     | 	特殊变量，如 lambda 中的 `$0` |
|   `%`    |              Percent sign              | 37  |  25  |  ✓  |     |     |          	求余           |
|   `&`    |               Ampersand                | 38  |  26  |  ✓  |     |     |        	按位与；逻辑与        |
|   `'`    |             	Single quote              | 39  |  27  |     |  ✓  |     |          	字符           |
|   `(`    |   Open parenthesis (or open bracket)   | 40  |  28  |     |  ✓  |     |     	优先级；函数定义；函数调用     |
|   `)`    |  Close parenthesis (or close bracket)  | 41  |  29  |     |  ✓  |     |         	配对`(`         |
|   `*`    |                Asterisk                | 42  |  2a  |  ✓  |     |     |         	乘法；指针         |
|   `+`    |                  Plus                  | 43  |  2b  |  ✓  |     |     |         	加法；正数         |
|   `,`    |                 Comma                  | 44  |  2c  |     |     |  ✓  |         	成员分割          |
|   `-`    |             	Hyphen-minus              | 45  |  2d  |  ✓  |     |     |         	减法；负数         |
|   `.`    |        Period, dot or full stop        | 46  |  2e  |     |     |     |         	成员访问          |
|   `/`    |            Slash or divide             | 47  |  2f  |  ✓  |     |     |         	除法；注释         |
|   `:`    |                 Colon                  | 58  |  3a  |     |     |  ✓  |         	类型分割          |
|   `;`    |               Semicolon                | 59  |  3b  |     |     |  ✓  |         	表达式分割         |
|   `<`    |   Less than (or open angled bracket)   | 60  |  3c  |  ✓  |     |     |         	小于；左移         |
|   `=`    |                 Equals                 | 61  |  3d  |  ✓  |     |     |         	赋值；等于         |
|   `>`    | Greater than (or close angled bracket) | 62  |  3e  |  ✓  |     |     |      	大于；右移；缩进字符串      |
|   `?`    |             Question mark              | 63  |  3f  |  ✓  |     |     |         	可选运算          |
|   `@`    |                At sign                 | 64  |  40  |     |     |     |           	宏           |
|   `[`    |            Opening bracket             | 91  |  5b  |     |  ✓  |     |      	类型运算；编译器表达式      |
|   `\`    |               Backslash                | 92  |  5c  |     |     |     |        	转义；字符串         |
|   `]`    |            Closing bracket             | 93  |  5d  |     |  ✓  |     |         	配对`[`         |
|   `^`    |          	Caret - circumflex           | 94  |  5e  |  ✓  |     |     |        	异或；托管引用        |
|   `_`    |               Underscore               | 95  |  5f  |     |     |     |          	标识符          |
| `` ` ``	 |              Grave accent              | 96	 | 60 	 |     |     |     |         原始标识符          |
|   `{`    |             Opening brace              | 123 |  7b  |     |  ✓  |     |      	代码块；lambda       |
|   `\|`   |              Vertical bar              | 124 |  7c  |  ✓  |     |     |        	按位或；逻辑或        |
|   `}`    |             Closing brace              | 125 |  7d  |     |  ✓  |     |         	配对`{`         |
|   `~`    |        Equivalency sign - tilde        | 126 |  7e  |  ✓  |     |     |         	按位取反          |

### 1.2 Token 类型

#### 1.2.1 标识符 Identifier
##### 1.2.1.1 合法标识符
##### 1.2.1.1 关键字

#### 1.2.2 运算符 Operator

#### 1.2.3 内置符号 Key Mark

#### 1.2.4 整数 Integer

#### 1.2.5 浮点 Float

#### 1.2.6 字符 Character
##### 1.2.6.1 字面量
##### 1.2.6.2 转义

#### 1.2.7 字符串 String
##### 1.2.7.1 字面量
##### 1.2.7.2 转义

## 2. 类型 Types

## 3. 表达式 Expressions
### 3.9 编译时计算

## 4. 声明 Declarations

## 5. 注解 Annotations

## 6. 模式 Patterns

## 7. 泛型 Generics

## 8. 宏 Macros
