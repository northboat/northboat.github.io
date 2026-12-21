public class MethodInfo {
    public String methodName;
    public String returnType;
    public List<String> parameters;
    public List<String> calls = new ArrayList<>();
}

public class ClassInfo {
    public String className;
    public List<MethodInfo> methods = new ArrayList<>();
}
