package cgen

import (
	"fmt"
	"sort"
	"strconv"

	"lin/internal/ir"
	"lin/internal/sem"
)

func (g *emitter) emitRootForType(varExpr string, t sem.Type) {
	switch v := t.(type) {
	case *sem.PointerType, *sem.ListType, *sem.MapType, *sem.SetType:
		g.emitRootPush(varExpr)
	case *sem.BasicType:
		if v.Kind == sem.BasicString {
			g.rootSeq++
			id := g.rootSeq
			g.linef("LinGcRootFrame _lin_rf_%d;", id)
			g.linef("lin_gc_push_traced(&_lin_rf_%d, &%s, lin_gc_trace_str);", id, varExpr)
		} else if v.Kind == sem.BasicStringBuilder || v.Kind == sem.BasicMutex {
			g.emitRootPush(varExpr)
		}
	case *sem.DynType:
		g.emitRootPush(varExpr + ".data")
	case *sem.FuncType:
		g.emitRootPush(varExpr + ".env")
	case *sem.StructType:
		g.rootSeq++
		id := g.rootSeq
		g.linef("LinGcRootFrame _lin_rf_%d;", id)
		g.linef("lin_gc_push_traced(&_lin_rf_%d, &%s, lin_trace_S_%s);", id, varExpr, v.Name)
	case *sem.EnumType:
		g.rootSeq++
		id := g.rootSeq
		g.linef("LinGcRootFrame _lin_rf_%d;", id)
		g.linef("lin_gc_push_traced(&_lin_rf_%d, &%s, lin_trace_E_%s);", id, varExpr, v.Name)
	}
}

func gcElemKindAndDesc(t sem.Type) (string, string) {
	switch v := t.(type) {
	case *sem.PointerType, *sem.ListType, *sem.MapType, *sem.SetType:
		return "LIN_ELEM_PTR", "NULL"
	case *sem.BasicType:
		if v.Kind == sem.BasicString {
			return "LIN_ELEM_STR", "NULL"
		}
		if v.Kind == sem.BasicStringBuilder || v.Kind == sem.BasicMutex {
			return "LIN_ELEM_PTR", "NULL"
		}
		return "LIN_ELEM_RAW", "NULL"
	case *sem.StructType:
		return "LIN_ELEM_STRUCT", "&lin_td_S_" + v.Name
	case *sem.EnumType:
		return "LIN_ELEM_STRUCT", "&lin_td_E_" + v.Name
	default:
		return "LIN_ELEM_RAW", "NULL"
	}
}

func (g *emitter) emitContainerHelpers() {
	// 1. Typed List[T] / Slice[T] helpers
	listKeys := make([]string, 0, len(g.listTypes))
	for k := range g.listTypes {
		listKeys = append(listKeys, k)
	}
	sort.Strings(listKeys)
	for _, k := range listKeys {
		et := g.listTypes[k]
		ct := cType(et)
		ek, ed := gcElemKindAndDesc(et)
		g.linef("static LinList *lin_list_new_%s(int64_t cap) { return lin_list_new_traced(sizeof(%s), cap, %s, %s); }", k, ct, ek, ed)
		g.linef("static void lin_list_push_%s(LinList *l, %s val) {", k, ct)
		g.indent++
		g.line("lin_list_ensure(l, l->len + 1);")
		g.linef("((%s *)l->data)[l->len++] = val;", ct)
		g.indent--
		g.line("}")
		g.linef("static %s lin_list_pop_%s(LinList *l) {", ct, k)
		g.indent++
		g.line("lin_list_check_bounds(l->len - 1, l->len);")
		g.linef("return ((%s *)l->data)[--l->len];", ct)
		g.indent--
		g.line("}")
		g.linef("static %s *lin_list_at_%s(LinList *l, int64_t idx) {", ct, k)
		g.indent++
		g.line("lin_list_check_bounds(idx, l->len);")
		g.linef("return &((%s *)l->data)[idx];", ct)
		g.indent--
		g.line("}")
		g.linef("static %s *lin_slice_at_%s(LinSlice s, int64_t idx) {", ct, k)
		g.indent++
		g.line("lin_list_check_bounds(idx, s.len);")
		g.linef("return &((%s *)s.data)[idx];", ct)
		g.indent--
		g.line("}")
		g.linef("static LinList *lin_list_from_%s(%s *items, int64_t count) {", k, ct)
		g.indent++
		g.linef("LinList *l = lin_list_new_%s(count > 4 ? count : 4);", k)
		g.line("for (int64_t i = 0; i < count; i++) {")
		g.indent++
		g.linef("((%s *)l->data)[i] = items[i];", ct)
		g.indent--
		g.line("}")
		g.line("l->len = count;")
		g.line("return l;")
		g.indent--
		g.line("}")
		g.line("")
	}

	// 2. Typed Map[K, V] helpers
	mapKeys := make([]string, 0, len(g.mapTypes))
	for k := range g.mapTypes {
		mapKeys = append(mapKeys, k)
	}
	sort.Strings(mapKeys)
	for _, k := range mapKeys {
		mt := g.mapTypes[k]
		kct := cType(mt.Key)
		vct := cType(mt.Val)
		kk, _ := gcElemKindAndDesc(mt.Key)
		vk, vd := gcElemKindAndDesc(mt.Val)
		hashFn, eqFn := mapHashEqFns(mt.Key)
		g.linef("static LinMap *lin_map_new_%s(void) { return lin_map_new_traced(sizeof(%s), sizeof(%s), %s, %s, %s, %s, %s); }", k, kct, vct, hashFn, eqFn, kk, vk, vd)
		g.linef("static void lin_map_set_%s(LinMap *m, %s key, %s val) { lin_map_set(m, &key, &val); }", k, kct, vct)
		g.linef("static %s lin_map_get_or_%s(LinMap *m, %s key, %s def) { %s out = def; lin_map_get(m, &key, &out); return out; }", vct, k, kct, vct, vct)
		g.linef("static bool lin_map_has_%s(LinMap *m, %s key) { return lin_map_has(m, &key); }", k, kct)
		g.linef("static bool lin_map_del_%s(LinMap *m, %s key) { return lin_map_delete(m, &key); }", k, kct)
		g.line("")
	}

	// 3. Typed Set[T] helpers
	setKeys := make([]string, 0, len(g.setTypes))
	for k := range g.setTypes {
		setKeys = append(setKeys, k)
	}
	sort.Strings(setKeys)
	for _, k := range setKeys {
		et := g.setTypes[k]
		ect := cType(et)
		hashFn, eqFn := mapHashEqFns(et)
		g.linef("static LinMap *lin_set_new_%s(void) { return lin_map_new(sizeof(%s), 0, %s, %s); }", k, ect, hashFn, eqFn)
		g.linef("static void lin_set_add_%s(LinMap *s, %s val) { lin_map_set(s, &val, NULL); }", k, ect)
		g.linef("static bool lin_set_has_%s(LinMap *s, %s val) { return lin_map_has(s, &val); }", k, ect)
		g.linef("static bool lin_set_del_%s(LinMap *s, %s val) { return lin_map_delete(s, &val); }", k, ect)
		g.line("")
	}
}

func mapHashEqFns(keyType sem.Type) (string, string) {
	if sem.Equal(keyType, sem.TypString) {
		return "lin_hash_str", "lin_eq_str_ptr"
	}
	return "lin_hash_i64", "lin_eq_i64_ptr"
}

func (g *emitter) emitStructDebug(st *sem.StructType) {
	g.linef("static LinString lin_debug_S_%s(lin_T_%s v) {", st.Name, st.Name)
	g.indent++
	g.line("(void)v;")
	g.line("LinStringBuilder *sb = lin_sb_new();")
	g.linef("lin_sb_append(sb, lin_str_lit(%s, %d));", strconv.Quote(st.Name+"{ "), len(st.Name)+2)
	for i, f := range st.Fields {
		if i > 0 {
			g.line(`lin_sb_append(sb, lin_str_lit(", ", 2));`)
		}
		prefix := f.Name + ": "
		g.linef("lin_sb_append(sb, lin_str_lit(%s, %d));", strconv.Quote(prefix), len(prefix))
		g.linef("lin_sb_append(sb, %s);", g.emitDebugExpr(f.Type, "v.f_"+f.Name))
	}
	g.line(`lin_sb_append(sb, lin_str_lit(" }", 2));`)
	g.line("return lin_sb_build(sb);")
	g.indent--
	g.line("}")
	g.line("")
}

func (g *emitter) emitEnumDebug(en *sem.EnumType) {
	g.linef("static LinString lin_debug_E_%s(lin_E_%s v) {", en.Name, en.Name)
	g.indent++
	g.line("switch (v.tag) {")
	for _, variant := range en.Variants {
		g.linef("case %d: {", variant.Tag)
		g.indent++
		if len(variant.Fields) == 0 {
			label := en.Name + "." + variant.Name
			g.linef("return lin_str_lit(%s, %d);", strconv.Quote(label), len(label))
		} else {
			g.line("LinStringBuilder *sb = lin_sb_new();")
			prefix := en.Name + "." + variant.Name + "("
			g.linef("lin_sb_append(sb, lin_str_lit(%s, %d));", strconv.Quote(prefix), len(prefix))
			for i, ft := range variant.Fields {
				if i > 0 {
					g.line(`lin_sb_append(sb, lin_str_lit(", ", 2));`)
				}
				fieldExpr := fmt.Sprintf("v.payload.v_%s.f_%d", variant.Name, i)
				g.linef("lin_sb_append(sb, %s);", g.emitDebugExpr(ft, fieldExpr))
			}
			g.line(`lin_sb_append(sb, lin_str_lit(")", 1));`)
			g.line("return lin_sb_build(sb);")
		}
		g.indent--
		g.line("}")
	}
	g.line(`default: return lin_str_lit("<enum>", 6);`)
	g.line("}")
	g.indent--
	g.line("}")
	g.line("")
}

func (g *emitter) emitDebugExpr(t sem.Type, expr string) string {
	switch v := t.(type) {
	case *sem.BasicType:
		switch v.Kind {
		case sem.BasicI8, sem.BasicI16, sem.BasicI32, sem.BasicI64,
			sem.BasicU8, sem.BasicU16, sem.BasicU32, sem.BasicU64:
			return fmt.Sprintf("lin_i64_to_str((int64_t)(%s))", expr)
		case sem.BasicBool:
			return fmt.Sprintf("((%s) ? lin_str_lit(\"true\", 4) : lin_str_lit(\"false\", 5))", expr)
		case sem.BasicString:
			return fmt.Sprintf("lin_str_concat(lin_str_lit(\"\\\"\", 1), lin_str_concat(%s, lin_str_lit(\"\\\"\", 1)))", expr)
		default:
			label := v.String()
			return fmt.Sprintf("lin_str_lit(%s, %d)", strconv.Quote(label), len(label))
		}
	case *sem.StructType:
		return fmt.Sprintf("lin_debug_S_%s(%s)", v.Name, expr)
	case *sem.EnumType:
		return fmt.Sprintf("lin_debug_E_%s(%s)", v.Name, expr)
	default:
		label := t.String()
		return fmt.Sprintf("lin_str_lit(%s, %d)", strconv.Quote(label), len(label))
	}
}

func (g *emitter) emitRuntimeCall(rc *ir.RuntimeCall) string {
	switch rc.Kind {
	case "NewList":
		lt := rc.RecvType.(*sem.ListType)
		return fmt.Sprintf("lin_list_new_%s(4)", sem.TypeKey(lt.Elem))
	case "NewMap":
		return fmt.Sprintf("lin_map_new_%s()", sem.TypeKey(rc.RecvType))
	case "NewSet":
		st := rc.RecvType.(*sem.SetType)
		return fmt.Sprintf("lin_set_new_%s()", sem.TypeKey(st.Elem))
	case "NewStringBuilder":
		return "lin_sb_new()"
	case "NewMutex":
		return "lin_mutex_new()"
	case "I64ToString":
		return fmt.Sprintf("lin_i64_to_str(%s)", g.emitExpr(rc.Args[0]))
	case "Args":
		return "lin_os_args()"
	case "Env":
		return fmt.Sprintf("lin_os_env(%s)", g.emitExpr(rc.Args[0]))
	case "ReadFile":
		return fmt.Sprintf("lin_os_read_file(%s)", g.emitExpr(rc.Args[0]))
	case "WriteFile":
		return fmt.Sprintf("lin_os_write_file(%s, %s)", g.emitExpr(rc.Args[0]), g.emitExpr(rc.Args[1]))
	case "RunCmd":
		return fmt.Sprintf("lin_os_run_cmd(%s)", g.emitExpr(rc.Args[0]))
	case "GcCollect":
		return "lin_gc_collect()"
	case "Exit":
		return fmt.Sprintf("lin_os_exit(%s)", g.emitExpr(rc.Args[0]))
	case "TypeName":
		name := rc.RecvType.String()
		return fmt.Sprintf("lin_str_lit(%s, %d)", strconv.Quote(name), len(name))
	case "DebugString":
		return g.emitDebugExpr(rc.RecvType, g.emitExpr(rc.Args[0]))
	case "String.Len":
		return fmt.Sprintf("lin_str_len(%s)", g.emitExpr(rc.Recv))
	case "String.ByteAt":
		return fmt.Sprintf("lin_str_byte_at(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "String.Slice":
		return fmt.Sprintf("lin_str_slice(%s, %s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]), g.emitExpr(rc.Args[1]))
	case "String.Contains":
		return fmt.Sprintf("lin_str_contains(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "String.StartsWith":
		return fmt.Sprintf("lin_str_starts_with(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "StringBuilder.Append":
		return fmt.Sprintf("lin_sb_append(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "StringBuilder.AppendI64":
		return fmt.Sprintf("lin_sb_append_i64(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "StringBuilder.AppendChar":
		return fmt.Sprintf("lin_sb_append_char(%s, %s)", g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "StringBuilder.Len":
		return fmt.Sprintf("lin_sb_len(%s)", g.emitExpr(rc.Recv))
	case "StringBuilder.Build":
		return fmt.Sprintf("lin_sb_build(%s)", g.emitExpr(rc.Recv))
	case "Mutex.Lock":
		return fmt.Sprintf("lin_mutex_lock(%s)", g.emitExpr(rc.Recv))
	case "Mutex.Unlock":
		return fmt.Sprintf("lin_mutex_unlock(%s)", g.emitExpr(rc.Recv))
	case "List.Push":
		lt := rc.RecvType.(*sem.ListType)
		return fmt.Sprintf("lin_list_push_%s(%s, %s)", sem.TypeKey(lt.Elem), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "List.Pop":
		lt := rc.RecvType.(*sem.ListType)
		return fmt.Sprintf("lin_list_pop_%s(%s)", sem.TypeKey(lt.Elem), g.emitExpr(rc.Recv))
	case "List.Len":
		return fmt.Sprintf("lin_list_len(%s)", g.emitExpr(rc.Recv))
	case "List.Clear":
		return fmt.Sprintf("lin_list_clear(%s)", g.emitExpr(rc.Recv))
	case "Slice.Len":
		return fmt.Sprintf("(%s).len", g.emitExpr(rc.Recv))
	case "Map.Set":
		return fmt.Sprintf("lin_map_set_%s(%s, %s, %s)", sem.TypeKey(rc.RecvType), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]), g.emitExpr(rc.Args[1]))
	case "Map.GetOr":
		return fmt.Sprintf("lin_map_get_or_%s(%s, %s, %s)", sem.TypeKey(rc.RecvType), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]), g.emitExpr(rc.Args[1]))
	case "Map.Has":
		return fmt.Sprintf("lin_map_has_%s(%s, %s)", sem.TypeKey(rc.RecvType), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "Map.Delete":
		return fmt.Sprintf("lin_map_del_%s(%s, %s)", sem.TypeKey(rc.RecvType), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "Map.Len":
		return fmt.Sprintf("lin_map_len(%s)", g.emitExpr(rc.Recv))
	case "Set.Add":
		st := rc.RecvType.(*sem.SetType)
		return fmt.Sprintf("lin_set_add_%s(%s, %s)", sem.TypeKey(st.Elem), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "Set.Has":
		st := rc.RecvType.(*sem.SetType)
		return fmt.Sprintf("lin_set_has_%s(%s, %s)", sem.TypeKey(st.Elem), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "Set.Delete":
		st := rc.RecvType.(*sem.SetType)
		return fmt.Sprintf("lin_set_del_%s(%s, %s)", sem.TypeKey(st.Elem), g.emitExpr(rc.Recv), g.emitExpr(rc.Args[0]))
	case "Set.Len":
		return fmt.Sprintf("lin_map_len(%s)", g.emitExpr(rc.Recv))
	default:
		return "0"
	}
}
