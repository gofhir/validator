import subprocess,sys,time,os,re
R="copy/"
M=[
("M1","pkg/structural/structural.go","	if !strings.HasPrefix(typeName, fhirPathTypes) {\n		return nil\n	}","	if true {\n		return nil\n	}"),
("M2","pkg/structural/structural.go","	if !hasExtension(value) {\n		return\n	}","	if true {\n		return\n	}"),
("M3","pkg/structural/structural.go","		v.validateShadowContent(value, fhirPath+\".\"+key, basePath, ctx, result)","		if !hasExtension(value) {\n			v.validateShadowContent(value, fhirPath+\".\"+key, basePath, ctx, result)\n		}"),
("M4","pkg/structural/structural.go","!slices.Contains(v.registry.ElementRepresentation(node), registry.RepresentationXMLAttr)","!(strings.HasSuffix(node.Def.Path, \".id\") || node.Def.Path == \"Extension.url\")"),
("M5","pkg/structural/structural.go","		v.validateShadowContent(value, fhirPath+\".\"+key, basePath, ctx, result)","		_ = basePath"),
("M6","pkg/validator/primitive_shadow_system_types_test.go","	if !slices.Equal(got, want) {","	if !slices.Equal(slices.Compact(slices.Clone(got)), slices.Compact(slices.Clone(want))) {"),
("M7","pkg/registry/instance_children.go","	typeCode = r.ResolveTypeCode(node, typeCode)\n	if typeCode == \"\" {\n		return InstanceChildren{}","	if typeCode == \"\" && len(node.Def.Type) == 1 {\n		typeCode = node.Def.Type[0].Code\n	}\n	if typeCode == \"\" {\n		return InstanceChildren{}"),
("M7b(childrenOf)","pkg/registry/instance_children.go","	code := r.ResolveTypeCode(node, typeCode)","	code := typeCode\n	if code == \"\" && len(node.Def.Type) == 1 {\n		code = node.Def.Type[0].Code\n	}"),
("M8","pkg/constraint/tree.go","	return v.registry.ResolveTypeCode(layer, typeCode)","	if typeCode == \"\" && len(layer.Def.Type) == 1 {\n		return layer.Def.Type[0].Code\n	}\n	return typeCode"),
("M9","pkg/structural/structural.go","		_, ok := val[extensionKey]\n		return ok","		_, ok := val[extensionKey]\n		_, okid := val[\"id\"]\n		return ok || okid"),
("M10","pkg/registry/element_property.go","	v, _ := elementProperty(r, node, func(def *ElementDefinition) ([]string, bool) {\n		return def.Representation, len(def.Representation) > 0\n	})\n	return v","	return node.Def.Representation"),
("M11","pkg/structural/structural.go","	if fhirType := v.registry.ElementFHIRType(node); fhirType != \"\" && v.isPrimitiveType(fhirType) {\n		return resolved\n	}\n	return nil","	return resolved"),
("M12","pkg/extension/context.go","	return v.registry.ResolveTypeCode(node, typeCode)","	if typeCode == \"\" && len(node.Def.Type) == 1 {\n		return node.Def.Type[0].Code\n	}\n	return typeCode"),
("M13","pkg/registry/element_property.go","		return strings.ToLower(strings.TrimPrefix(t.Code, fhirPathSystemTypes))","		return t.Code"),
("M14","pkg/registry/element_property.go","	if node.sd == nil {\n		return nil\n	}\n	var basePath","	if true {\n		return nil\n	}\n	var basePath"),
("M15","pkg/structural/structural.go","	if fhirType := v.registry.ElementFHIRType(node); fhirType != \"\" && v.isPrimitiveType(fhirType) {","	if fhirType := registry.FHIRTypeOf(&resolved.elemDef.Type[0]); fhirType != \"\" && v.isPrimitiveType(fhirType) {"),
("M16","pkg/registry/element_property.go","	p := node.Parent\n	if p == nil ||","	if true {\n		return nil\n	}\n	p := node.Parent\n	if p == nil ||"),
("M17","pkg/registry/element_property.go","	v, _ := elementProperty(r, node, func(def *ElementDefinition) ([]string, bool) {\n		return def.Representation, len(def.Representation) > 0\n	})\n	return v","	for n, hops := node, 0; n != nil && n.Def != nil && hops < 64; hops++ {\n		if len(n.Def.Representation) > 0 {\n			return n.Def.Representation\n		}\n		n = r.inBaseChain(n)\n	}\n	return nil"),
("A1 shadow gate always skips","pkg/constraint/tree.go","	if !shadowed && registry.IsSystemTyped(layer) {","	if registry.IsSystemTyped(layer) {"),
("E1 siblings never","pkg/extension/extension.go","	if !hasShadowOf(ext, child.Name()) {","	if true {"),
("E2 nested shadow never","pkg/structural/structural.go","		if hasShadowKey(val) {","		if false {"),
("O1 shadowBase not applied","pkg/structural/structural.go","if inShadow, ok := ctx.shadowBase[fhirPath]; ok {","if inShadow, ok := ctx.shadowBase[fhirPath]; ok && false {"),
("O2 hasExtension ignores arrays","pkg/structural/structural.go","	case []any:\n		return slices.ContainsFunc(val, hasExtension)","	case []any:\n		return false"),
("O3 inBaseChain skips base.path","pkg/registry/element_property.go","		if basePath != \"\" {","		if basePath != \"\" && false {"),
("O4 no property hops","pkg/registry/element_property.go","!seen.add(node) {\n		if v, ok := get(node.Def)","!seen.add(node) && seen.n <= 1 {\n		if v, ok := get(node.Def)"),
("O5 array item xmlAttr only first","pkg/structural/structural.go","		for i, item := range val {\n			if hasExtension(item) {","		for i, item := range val {\n			if i == 0 && hasExtension(item) {"),
("M18 downstream ignores the base fallback","pkg/registry/element_property.go","		if declared := r.ElementFHIRType(node); declared != \"\" {\n			return declared\n		}","		if declared := DeclaredFHIRType(t); declared != \"\" {\n			return declared\n		}"),
("M19 dom-6 hidden in the contained comparison","pkg/validator/primitive_shadow_system_types_test.go","(!keepDom6 && strings.Contains","(strings.Contains"),
("N1 ResolveTypeCode derefs node first","pkg/registry/element_property.go","	// Un código que no es de FHIRPath no depende","	_ = node.Def.Type\n	// Un código que no es de FHIRPath no depende"),
("N2 restore 32-hop cutoff","pkg/registry/element_property.go","	for node != nil && node.Def != nil && !seen.add(node) {","	for hops := 0; hops < 32 && node != nil && node.Def != nil && !seen.add(node); hops++ {"),
("N3 hop cutoff in inBaseChain","pkg/registry/element_property.go","	for sd.BaseDefinition != \"\" {","	for hops := 0; hops < 32 && sd.BaseDefinition != \"\"; hops++ {"),
("N4 cycle: no identity check in base chain","pkg/registry/element_property.go","if next == nil || seen.add(next) {","if next == nil {"),
]
only=sys.argv[1:] 
t0=time.time()
for mid,f,old,new in M:
    if only and mid.split()[0] not in only: continue
    p=R+f; src=open(p).read(); orig=src
    if src.count(old)!=1:
        print(mid,"PATTERN-MISMATCH",src.count(old)); continue
    open(p,"w").write(src.replace(old,new))
    t=time.time()
    try:
        r=subprocess.run(["go","test","-count=1","-failfast","-run","PrimitiveShadow|NormalizeKeeps|NormalizeNull|ResolveTypeCode|TypeChildrenOfNil","./pkg/validator","./pkg/structural","./pkg/registry"],cwd=R,capture_output=True,text=True,timeout=900)
        out=r.stdout+r.stderr
    finally:
        open(p,"w").write(orig)
    open(f"out/{mid.split()[0]}.txt","w").write(out)
    fails=re.findall(r"--- FAIL: (\S+)",out)
    build="[build failed]" in out
    first=[x for x in fails if x.count("/")==0] 
    res="BUILDFAIL" if build else ("KILLED by "+"; ".join(fails[:3]) if r.returncode else "SURVIVED")
    print(f"{mid}: {res} ({time.time()-t:.0f}s)",flush=True)
print("total",time.time()-t0)
