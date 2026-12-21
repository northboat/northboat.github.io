public class ProjectAnalyzer {
    
    private Map<String, String> pathToSource = new HashMap<>();
    private Map<String, CompilationUnit> pathToAst = new HashMap<>();

    public void analyzeDirectory(File root) {
        File[] files = root.listFiles(f -> f.getName().endsWith(".java"));
        if (files == null) return;

        for (File file : files) {
            try {
                String content = Files.readString(file.toPath());
                pathToSource.put(file.getAbsolutePath(), content);
                CompilationUnit cu = StaticJavaParser.parse(content);
                pathToAst.put(file.getAbsolutePath(), cu);
            } catch (Exception e) {
                System.err.println("Error parsing " + file.getName());
            }
        }
    }

    public Map<String, CompilationUnit> getAstMap() {
        return pathToAst;
    }

    public Map<String, String> getSourceMap() {
        return pathToSource;
    }
}
