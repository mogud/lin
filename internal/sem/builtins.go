package sem

import "lin/internal/ast"

// RuntimeCallInfo records a resolved call to a built-in container, string, OS, reflect, or mutex op.
type RuntimeCallInfo struct {
	Kind     string // e.g. "List.Push", "Map.Set", "String.Len", "NewList", "TypeName", "DebugString"
	RecvType Type   // Receiver type for method calls, or constructed container type for NewList/NewMap/NewSet
}

func (c *checker) checkBuiltinFuncCall(call *ast.CallExpr, name string) (Type, bool) {
	switch name {
	case "NewList":
		if len(call.TypeArgs) != 1 || len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "NewList[T]() 期望 1 个类型参数和 0 个值参数")
			return TypInvalid, true
		}
		lt := &ListType{Elem: c.resolveType(call.TypeArgs[0])}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewList", RecvType: lt}
		return lt, true

	case "NewMap":
		if len(call.TypeArgs) != 2 || len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "NewMap[K, V]() 期望 2 个类型参数和 0 个值参数")
			return TypInvalid, true
		}
		kt := c.resolveType(call.TypeArgs[0])
		vt := c.resolveType(call.TypeArgs[1])
		if !Equal(kt, TypI64) && !Equal(kt, TypString) {
			c.diags.Errorf(call.Span(), "SEM026", "Map 键类型目前支持 I64 或 String，实际为 %s", kt)
		}
		mt := &MapType{Key: kt, Val: vt}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewMap", RecvType: mt}
		return mt, true

	case "NewSet":
		if len(call.TypeArgs) != 1 || len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "NewSet[T]() 期望 1 个类型参数和 0 个值参数")
			return TypInvalid, true
		}
		et := c.resolveType(call.TypeArgs[0])
		if !Equal(et, TypI64) && !Equal(et, TypString) {
			c.diags.Errorf(call.Span(), "SEM026", "Set 元素类型目前支持 I64 或 String，实际为 %s", et)
		}
		st := &SetType{Elem: et}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewSet", RecvType: st}
		return st, true

	case "NewStringBuilder":
		if len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "NewStringBuilder() 不接受参数")
		}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewStringBuilder", RecvType: TypStringBuilder}
		return TypStringBuilder, true

	case "NewMutex":
		if len(call.Args) != 1 || len(call.TypeArgs) > 1 {
			c.diags.Errorf(call.Span(), "SEM026", "NewMutex[T](init) 期望 1 个初始值参数和最多 1 个类型参数")
			return TypInvalid, true
		}
		var elemType Type
		if len(call.TypeArgs) == 1 {
			elemType = c.resolveType(call.TypeArgs[0])
			at := c.checkExpr(call.Args[0], elemType)
			if !Equal(at, elemType) && at != TypInvalid && elemType != TypInvalid {
				c.diags.Errorf(call.Args[0].Span(), "SEM026", "NewMutex 初始值类型不匹配：期望 %s，实际 %s", elemType, at)
			}
		} else {
			elemType = c.checkExpr(call.Args[0], nil)
		}
		mt := &MutexType{Elem: elemType}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewMutex", RecvType: mt}
		return mt, true

	case "NewChannel":
		if len(call.TypeArgs) != 1 || (len(call.Args) != 0 && len(call.Args) != 1) {
			c.diags.Errorf(call.Span(), "SEM026", "NewChannel[T]([cap]) 期望 1 个类型参数和 0 或 1 个容量参数")
			return TypInvalid, true
		}
		if len(call.Args) == 1 {
			ct := c.checkExpr(call.Args[0], TypI64)
			if !Equal(ct, TypI64) && ct != TypInvalid {
				c.diags.Errorf(call.Args[0].Span(), "SEM026", "NewChannel 容量参数必须是 I64，实际为 %s", ct)
			}
		}
		cht := &ChannelType{Elem: c.resolveType(call.TypeArgs[0])}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "NewChannel", RecvType: cht}
		return cht, true

	case "Spawn":
		fnType := &FuncType{Return: TypUnit}
		c.expectBuiltinArgs(call, "Spawn", fnType)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Spawn", RecvType: fnType}
		return TypTask, true

	case "I64ToString":
		c.expectBuiltinArgs(call, "I64ToString", TypI64)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "I64ToString"}
		return TypString, true

	case "Args":
		if len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "Args() 不接受参数")
		}
		lt := &ListType{Elem: TypString}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Args", RecvType: lt}
		return lt, true

	case "Env":
		c.expectBuiltinArgs(call, "Env", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Env"}
		return TypString, true

	case "ReadFile":
		c.expectBuiltinArgs(call, "ReadFile", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "ReadFile"}
		return TypString, true

	case "WriteFile":
		c.expectBuiltinArgs(call, "WriteFile", TypString, TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "WriteFile"}
		return TypBool, true

	case "IsDir":
		c.expectBuiltinArgs(call, "IsDir", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "IsDir"}
		return TypBool, true

	case "ListDir":
		c.expectBuiltinArgs(call, "ListDir", TypString)
		lt := &ListType{Elem: TypString}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "ListDir", RecvType: lt}
		return lt, true

	case "MkdirAll":
		c.expectBuiltinArgs(call, "MkdirAll", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "MkdirAll"}
		return TypBool, true

	case "RemoveFile":
		c.expectBuiltinArgs(call, "RemoveFile", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "RemoveFile"}
		return TypBool, true

	case "RunCmd":
		c.expectBuiltinArgs(call, "RunCmd", TypString)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "RunCmd"}
		return TypI64, true

	case "GcCollect":
		if len(call.Args) != 0 {
			c.diags.Errorf(call.Span(), "SEM026", "GcCollect() 不接受参数")
		}
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "GcCollect"}
		return TypUnit, true

	case "Exit":
		c.expectBuiltinArgs(call, "Exit", TypI64)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Exit"}
		return TypUnit, true

	case "TypeName":
		if len(call.Args) != 1 {
			c.diags.Errorf(call.Span(), "SEM026", "TypeName(x) 期望 1 个参数")
			return TypString, true
		}
		at := c.checkExpr(call.Args[0], nil)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "TypeName", RecvType: at}
		return TypString, true

	case "DebugString":
		if len(call.Args) != 1 {
			c.diags.Errorf(call.Span(), "SEM026", "DebugString(x) 期望 1 个参数")
			return TypString, true
		}
		at := c.checkExpr(call.Args[0], nil)
		c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "DebugString", RecvType: at}
		return TypString, true
	}
	return nil, false
}

func (c *checker) checkBuiltinMethodCall(call *ast.CallExpr, recvType Type, method string) (Type, bool) {
	switch rt := recvType.(type) {
	case *BasicType:
		switch rt.Kind {
		case BasicString:
			switch method {
			case "Len":
				c.expectBuiltinArgs(call, "String.Len")
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "String.Len", RecvType: rt}
				return TypI64, true
			case "ByteAt":
				c.expectBuiltinArgs(call, "String.ByteAt", TypI64)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "String.ByteAt", RecvType: rt}
				return TypI64, true
			case "Slice":
				c.expectBuiltinArgs(call, "String.Slice", TypI64, TypI64)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "String.Slice", RecvType: rt}
				return TypString, true
			case "Contains":
				c.expectBuiltinArgs(call, "String.Contains", TypString)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "String.Contains", RecvType: rt}
				return TypBool, true
			case "StartsWith":
				c.expectBuiltinArgs(call, "String.StartsWith", TypString)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "String.StartsWith", RecvType: rt}
				return TypBool, true
			}
		case BasicStringBuilder:
			switch method {
			case "Append":
				c.expectBuiltinArgs(call, "StringBuilder.Append", TypString)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "StringBuilder.Append", RecvType: rt}
				return TypUnit, true
			case "AppendI64":
				c.expectBuiltinArgs(call, "StringBuilder.AppendI64", TypI64)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "StringBuilder.AppendI64", RecvType: rt}
				return TypUnit, true
			case "AppendChar":
				c.expectBuiltinArgs(call, "StringBuilder.AppendChar", TypChar)
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "StringBuilder.AppendChar", RecvType: rt}
				return TypUnit, true
			case "Len":
				c.expectBuiltinArgs(call, "StringBuilder.Len")
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "StringBuilder.Len", RecvType: rt}
				return TypI64, true
			case "Build":
				c.expectBuiltinArgs(call, "StringBuilder.Build")
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "StringBuilder.Build", RecvType: rt}
				return TypString, true
			}
		case BasicTask:
			if method == "Join" {
				c.expectBuiltinArgs(call, "Task.Join")
				c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Task.Join", RecvType: rt}
				return TypUnit, true
			}
		}

	case *ListType:
		switch method {
		case "Push":
			c.expectBuiltinArgs(call, "List.Push", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "List.Push", RecvType: rt}
			return TypUnit, true
		case "Pop":
			c.expectBuiltinArgs(call, "List.Pop")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "List.Pop", RecvType: rt}
			return rt.Elem, true
		case "Len":
			c.expectBuiltinArgs(call, "List.Len")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "List.Len", RecvType: rt}
			return TypI64, true
		case "Clear":
			c.expectBuiltinArgs(call, "List.Clear")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "List.Clear", RecvType: rt}
			return TypUnit, true
		}

	case *SliceType:
		if method == "Len" {
			c.expectBuiltinArgs(call, "Slice.Len")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Slice.Len", RecvType: rt}
			return TypI64, true
		}

	case *MapType:
		switch method {
		case "Set":
			c.expectBuiltinArgs(call, "Map.Set", rt.Key, rt.Val)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Map.Set", RecvType: rt}
			return TypUnit, true
		case "GetOr":
			c.expectBuiltinArgs(call, "Map.GetOr", rt.Key, rt.Val)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Map.GetOr", RecvType: rt}
			return rt.Val, true
		case "Has":
			c.expectBuiltinArgs(call, "Map.Has", rt.Key)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Map.Has", RecvType: rt}
			return TypBool, true
		case "Delete":
			c.expectBuiltinArgs(call, "Map.Delete", rt.Key)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Map.Delete", RecvType: rt}
			return TypBool, true
		case "Len":
			c.expectBuiltinArgs(call, "Map.Len")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Map.Len", RecvType: rt}
			return TypI64, true
		}

	case *SetType:
		switch method {
		case "Add":
			c.expectBuiltinArgs(call, "Set.Add", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Set.Add", RecvType: rt}
			return TypUnit, true
		case "Has":
			c.expectBuiltinArgs(call, "Set.Has", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Set.Has", RecvType: rt}
			return TypBool, true
		case "Delete":
			c.expectBuiltinArgs(call, "Set.Delete", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Set.Delete", RecvType: rt}
			return TypBool, true
		case "Len":
			c.expectBuiltinArgs(call, "Set.Len")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Set.Len", RecvType: rt}
			return TypI64, true
		}

	case *ChannelType:
		switch method {
		case "Send":
			c.expectBuiltinArgs(call, "Channel.Send", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Channel.Send", RecvType: rt}
			return TypUnit, true
		case "Recv":
			c.expectBuiltinArgs(call, "Channel.Recv")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Channel.Recv", RecvType: rt}
			return rt.Elem, true
		case "Close":
			c.expectBuiltinArgs(call, "Channel.Close")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Channel.Close", RecvType: rt}
			return TypUnit, true
		case "Len":
			c.expectBuiltinArgs(call, "Channel.Len")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Channel.Len", RecvType: rt}
			return TypI64, true
		case "IsClosed":
			c.expectBuiltinArgs(call, "Channel.IsClosed")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Channel.IsClosed", RecvType: rt}
			return TypBool, true
		}

	case *MutexType:
		switch method {
		case "With":
			cbType := &FuncType{Params: []Type{&PointerType{Elem: rt.Elem}}, Return: TypUnit}
			c.expectBuiltinArgs(call, "Mutex.With", cbType)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Mutex.With", RecvType: rt}
			return TypUnit, true
		case "Get":
			c.expectBuiltinArgs(call, "Mutex.Get")
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Mutex.Get", RecvType: rt}
			return rt.Elem, true
		case "Set":
			c.expectBuiltinArgs(call, "Mutex.Set", rt.Elem)
			c.prog.RuntimeCalls[call] = &RuntimeCallInfo{Kind: "Mutex.Set", RecvType: rt}
			return TypUnit, true
		}
	}
	return nil, false
}

func (c *checker) expectBuiltinArgs(call *ast.CallExpr, name string, want ...Type) {
	if len(call.Args) != len(want) {
		c.diags.Errorf(call.Span(), "SEM026", "%s 期望 %d 个参数，实际 %d 个", name, len(want), len(call.Args))
		for _, a := range call.Args {
			c.checkExpr(a, nil)
		}
		return
	}
	for i, wt := range want {
		at := c.checkExpr(call.Args[i], wt)
		if !c.checkAssignable(wt, at, call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM026", "%s 第 %d 个参数类型不匹配：期望 %s，实际 %s", name, i+1, wt, at)
		}
	}
}
