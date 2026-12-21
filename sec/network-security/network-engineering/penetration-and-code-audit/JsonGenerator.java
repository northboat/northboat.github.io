public class JsonGenerator {

    private final Map<String, CompilationUnit> pathToAst;

    public JsonGenerator(Map<String, CompilationUnit> pathToAst) {
        this.pathToAst = pathToAst;
    }

    public String generateJson() {
        Map<String, Object> output = new HashMap<>();

        for (Map.Entry<String, CompilationUnit> entry : pathToAst.entrySet()) {
            String filePath = entry.getKey();
            CompilationUnit cu = entry.getValue();

            List<ClassInfo> classInfos = new ArrayList<>();

            for (TypeDeclaration<?> type : cu.getTypes()) {
                if (type.isClassOrInterfaceDeclaration()) {
                    ClassOrInterfaceDeclaration clazz = (ClassOrInterfaceDeclaration) type;

                    ClassInfo classInfo = new ClassInfo();
                    classInfo.className = clazz.getNameAsString();

                    for (MethodDeclaration method : clazz.getMethods()) {
                        MethodInfo methodInfo = new MethodInfo();
                        methodInfo.methodName = method.getNameAsString();
                        methodInfo.returnType = method.getTypeAsString();
                        methodInfo.parameters = method.getParameters().stream()
                            .map(p -> p.getTypeAsString() + " " + p.getNameAsString())
                            .toList();

                        // 👇 提取调用的方法
                        method.findAll(MethodCallExpr.class).forEach(call -> {
                            methodInfo.calls.add(call.getNameAsString());
                        });

                        classInfo.methods.add(methodInfo);
                    }

                    classInfos.add(classInfo);
                }
            }

            output.put(filePath, classInfos);
        }

        Gson gson = new GsonBuilder().setPrettyPrinting().create();
        return gson.toJson(output);
    }
}
