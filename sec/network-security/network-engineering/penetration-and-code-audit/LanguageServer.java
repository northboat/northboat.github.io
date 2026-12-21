@Service
@Getter
public class LanguageServerServiceImpl implements LanguageServerService {

    @Setter
    private int openTimeout; // didOpen 单个文件的超时时间，默认为 2s
    @Setter
    private int requestTimeout; // 正常请求的超时时间，如 references 和 documentSymbol
    private final String workspace;

    private final Logger logger = LogManager.getLogger(this.getClass().getName());
    private final LanguageServerConfig config;
    private final LanguageServerProcess process;
    private final LanguageServerConnection connection;
    private final LanguageServer server;
    private final TextDocumentService textDocumentService;
    private final WorkspaceService workspaceService;

    private final Map<String, CompletableFuture<Void>> lock;

    public LanguageServerServiceImpl(LanguageServerConfig config) {
        this.config = config;
        this.lock = new ConcurrentHashMap<>();

        this.process = new LanguageServerProcess(config);
        process.start();

        LanguageServerClient client = new LanguageServerClient(this);
        this.connection = new LanguageServerConnection(process, client);
        connection.connect();

        this.server = connection.getLauncher().getRemoteProxy();
        this.textDocumentService = server.getTextDocumentService();
        this.workspaceService = server.getWorkspaceService();

        server.initialize(LanguageServerConfig.getDefaultInitializeParams());

        openTimeout = 2;
        requestTimeout = 20;
        workspace = this.config.getWorkspace();
    }




    // 初始化文件目录并打开工作区中 root 目录下的所有 java 文件
    @Override
    public DidOpen initialize(String root) {
        logger.info("Initializing Project {}", root);
        DidOpen didOpen;
        try{
            didOpen = openAllJavaFiles(root);
        } catch (NoSuchFileException e){
            logger.error("didOpen error, no such file: {}", e.getMessage());
            return null;
        } catch (IOException | ExecutionException | InterruptedException e){
            logger.error("initialize error: {}", e.getMessage());
            return null;
        }
        if(didOpen == null){
            logger.error("didOpen return null: {}", root);
            return null;
        }
        return didOpen;
    }


    // 关闭 LS
    @Override
    public void shutdown() {
        try {
            if (server != null) {
                server.shutdown().get(2, TimeUnit.SECONDS);
                server.exit();
            }
        } catch (Exception e) {
            // Log error
            System.out.println(e.getMessage());
        } finally {
            if (process != null) {
                process.stop();
            }
        }
    }


    @Override
    // didOpen 打开文件，上锁
    public Boolean didOpen(String fileUri) {
        try{
            if(lock.containsKey(fileUri)){
                return waitUntilFileReady(fileUri);
            }
            String content = UriUtil.getURIContent(fileUri);
            DidOpenTextDocumentParams params = new DidOpenTextDocumentParams(
                new TextDocumentItem(fileUri, "java", 1, content)
            );
            textDocumentService.didOpen(params);
            lock.put(fileUri, new CompletableFuture<>());
            return waitUntilFileReady(fileUri);
        } catch (Exception e){
            logger.error("didOpen error: {}", e.getMessage());
            return false;
        }
    }

    public void openJavaFile(String fileUri){
        try{
            if(lock.containsKey(fileUri)){
                return;
            }
            String content = UriUtil.getURIContent(fileUri);
            DidOpenTextDocumentParams params = new DidOpenTextDocumentParams(
                new TextDocumentItem(fileUri, "java", 1, content)
            );
            textDocumentService.didOpen(params);
            lock.put(fileUri, new CompletableFuture<>());
        } catch (Exception e){
            logger.error("open Java file error: {}", e.getMessage());
        }
    }



    // 打开 root 目录下所有 java 文件
    public DidOpen openAllJavaFiles(String root) throws IOException, ExecutionException, InterruptedException {
        AtomicInteger count = new AtomicInteger();

        //        List<String> openFiles = new ArrayList<>();
        try (Stream<Path> walk = Files.walk(UriUtil.toFilePath(root))){
            walk.filter(p -> p.toString().endsWith(".java"))
                .forEach(p -> {
                    String uri = p.toUri().toString();
                    logger.info("Opening File: {}", uri);
                    openJavaFile(uri);
                    count.getAndIncrement();
                    //                        openFiles.add(uri);
                });
        }
        List<String> failedFiles = new ArrayList<>();
        for(String uri : lock.keySet()){
            logger.info("Waiting for File: {}", uri);
            if(!waitUntilFileReady(uri)){
                failedFiles.add(uri);
            }
        }
        return new DidOpen(count.get(), failedFiles);
    }


    // 锁阻塞
    public Boolean waitUntilFileReady(String fileUri) throws ExecutionException, InterruptedException {
        CompletableFuture<Void> future = lock.get(fileUri);
        if(future != null){
            try{
                future.get(openTimeout, TimeUnit.SECONDS);
            } catch (TimeoutException e){
                future.cancel(true);
                logger.error("File {} DidOpen Timeout, Future Canceled", fileUri);
                completeFuture(fileUri);
                return false;
            }
        }
        logger.info("Waiting Finished {}", fileUri);
        return true;
    }


    /**
     * 由 CustomLanguageClient 回调此方法来完成 Future 解锁
     */
    @Override
    public void completeFuture(String uri) {
        logger.info("Remove Future {}", uri);
        CompletableFuture<Void> future = lock.remove(uri);
        if (future != null) {
            future.complete(null);
        }
        logger.info("Current Lock Size: {}", lock.size());
        logger.info("Current Lock Content: {}", lock);
    }


    // 获取一个 uri 中的所有 DocumentSymbol
    private List<Either<SymbolInformation, DocumentSymbol>> documentSymbols(String fileUri) throws ExecutionException, InterruptedException, TimeoutException {
        //        System.out.println(fileUri);
        DocumentSymbolParams params = new DocumentSymbolParams(new TextDocumentIdentifier(fileUri));
        return textDocumentService.documentSymbol(params).get(requestTimeout, TimeUnit.SECONDS);
    }


    // 判断该标识符对应的是否为函数
    private Boolean isFunctionSymbol(DocumentSymbol symbol) {
        return symbol.getKind() == SymbolKind.Function || symbol.getKind() == SymbolKind.Method || symbol.getKind() == SymbolKind.Constructor;
    }


    // 在 AST 中递归按照函数名查找函数体
    private Optional<DocumentSymbol> findFunctionSymbol(DocumentSymbol symbol, String functionName){
        //        System.out.println(symbol);
        if(isFunctionSymbol(symbol) && symbol.getName().equals(functionName)){
            return Optional.of(symbol);
        }

        if(symbol.getChildren() == null){
            return Optional.empty();
        }
        for(DocumentSymbol child : symbol.getChildren()){
            Optional<DocumentSymbol> found = findFunctionSymbol(child, functionName);
            if(found.isPresent()){
                return found;
            }
        }
        return Optional.empty();
    }


    // 根据 uri 和 name 获取指定的函数 DocumentSymbol
    public DocumentSymbol getFunctionSymbol(String fileUri, String functionName) throws ExecutionException, InterruptedException, TimeoutException {
        //        fileUri = UriUtil.checkURI(fileUri);
        logger.info("Get Function Symbol: {}", fileUri);
        List<Either<SymbolInformation, DocumentSymbol>> symbols = documentSymbols(fileUri);

        for(Either<SymbolInformation, DocumentSymbol> symbol : symbols){
            System.out.println(symbol);
            Optional<DocumentSymbol> found = findFunctionSymbol(symbol.getRight(), functionName);
            if(found.isPresent()){
                return found.get();
            }
        }
        return null;
    }


    // 获取函数 Range
    private Optional<Range> getFunctionRange(String fileUri, String functionName) throws ExecutionException, InterruptedException, TimeoutException {
        DocumentSymbol symbol = getFunctionSymbol(fileUri, functionName);
        if(symbol == null){
            return Optional.empty();
        }
        return Optional.of(symbol.getSelectionRange());
    }


    private Boolean inRange(Range range, Position position) {
        return range.getStart().getLine() <= position.getLine() &&
            range.getEnd().getLine() >= position.getLine();
    }
    // 在 DocumentSymbol 中根据 Position 查找函数 DocumentSymbol
    private DocumentSymbol findFunctionContainingPosition(DocumentSymbol symbol, Position pos) {
        if(isFunctionSymbol(symbol) && inRange(symbol.getRange(), pos)){
            return symbol;
        }
        if(symbol.getChildren() != null){
            for(DocumentSymbol child : symbol.getChildren()){
                DocumentSymbol match = findFunctionContainingPosition(child, pos);
                if(match != null){
                    return match;
                }
            }
        }
        return null;
    }


    // 在 uri 中根据 Position 查找引用所在的函数
    private DocumentSymbol findEnclosingFunctionSymbol(String refUri, Position refPos) throws ExecutionException, InterruptedException {
        //        refUri = UriUtil.checkURI(refUri);
        DocumentSymbolParams params = new DocumentSymbolParams(new TextDocumentIdentifier(refUri));
        List<Either<SymbolInformation, DocumentSymbol>> symbols = textDocumentService.documentSymbol(params).get();

        for(Either<SymbolInformation, DocumentSymbol> symbol : symbols){
            if(symbol.isRight()){
                DocumentSymbol match = findFunctionContainingPosition(symbol.getRight(), refPos);
                if(match != null){
                    return match;
                }
            }
        }
        return null;
    }


    private String getBody(String uri, Range range) throws IOException {
        //        uri = UriUtil.checkURI(uri);
        // 读取目标文件内容
        String content = UriUtil.getURIContent(uri);

        // 提取方法体（粗暴方式：按行提取）
        int start = range.getStart().getLine();
        int end = range.getEnd().getLine();
        List<String> lines = content.lines().toList();
        return String.join("\n", lines.subList(start, end + 1));
    }



    @Override
    // 获取函数体内容
    public String getFunctionBody(String uri, String name) {
        //        uri = UriUtil.formatURI(workspace, uri);
        try{
            DocumentSymbol document = getFunctionSymbol(uri, name);
            if(document == null){
                logger.warn("Function Symbol {} {} Not Found", uri, name);
                return null;
            }
            System.out.println(document);
            Range range = document.getRange();
            String body = getBody(uri, range);
            logger.info("Got Function {} {} Body", uri, name);


            // A 的整个范围，尝试遍历高亮 Token 定位指定调用的函数
            //            TextDocumentIdentifier id = new TextDocumentIdentifier(uri);
            //            DocumentHighlightParams highlightParams = new DocumentHighlightParams(id, range.getStart());
            //            List<? extends DocumentHighlight> highlights = textDocumentService.documentHighlight(highlightParams).get();

            return body;
        } catch (Exception e){
            logger.error("Get Function Body Error: {}", e.getClass() + ": " + e.getMessage());
            return null;
        }
    }


    private ReferenceParams getReferenceParams(String uri, Range range) {
        ReferenceParams params = new ReferenceParams();
        params.setTextDocument(new TextDocumentIdentifier(uri));
        params.setPosition(range.getStart());
        params.setContext(new ReferenceContext(true));
        return params;
    }


    // 找到调用当前函数的所有函数
    public List<Reference> findReferences(String uri, String name) {
        //        uri = UriUtil.checkURI(uri);
        List<Reference> callers = new ArrayList<>();
        try{
            Optional<Range> targetRange = getFunctionRange(uri, name);
            if(targetRange.isEmpty()){
                logger.warn("Can't Find Target Function Range");
                throw new RuntimeException("Can't Find Function " + name + " in " + uri);
            }

            // TextDocumentService.references 有点问题，跨文件有时候找不全，应该是有的文件没有 didOpen 导致
            ReferenceParams params = getReferenceParams(uri, targetRange.get());
            List<? extends Location> refs = textDocumentService.references(params).get(requestTimeout, TimeUnit.SECONDS);

            logger.info("Found Function {} {} References", name, refs.size());

            // 根据 Location 找函数的 DocumentSymbol
            for(Location ref: refs){
                String refUri = ref.getUri(); // 方法所在文件
                Position refPos = ref.getRange().getStart(); // 起始位置用于定位 Symbol
                // 包括 name, kind. range, selectionRange, tags...
                DocumentSymbol refFuncSymbol = findEnclosingFunctionSymbol(refUri, refPos);

                if(refFuncSymbol != null){
                    String body = getBody(refUri, refFuncSymbol.getRange());
                    callers.add(new Reference(refUri, refFuncSymbol, body));
                }
            }
        } catch (Exception e){
            logger.error("Find References Error: {}", e.getMessage());
            //            e.printStackTrace();
            return null;
        }
        if(callers.isEmpty()){
            logger.warn("{} {} No Callers Found", uri, name);
            return null;
        }
        logger.info("Function {} {} Found {} Callers", uri, name, callers.size());
        return callers;
    }


    @Override
    public List<Reference> getReferences(String uri, String name) {
        //        uri = UriUtil.formatURI(workspace, uri);
        List<Reference> callers = findReferences(uri, name);
        if(callers == null || callers.isEmpty()){
            logger.warn("getReferences Warn: {} {} No Callers Found", uri, name);
            return null;
        }
        return callers;
    }


    @Override
    public Object findSymbol(String query){
        logger.info("Find Symbol {}", query);
        WorkspaceSymbolParams params = new WorkspaceSymbolParams(query);
        CompletableFuture<Either<List<? extends SymbolInformation>, List<? extends WorkspaceSymbol>>> future = workspaceService.symbol(params);
        try{
            Either<List<? extends SymbolInformation>, List<? extends WorkspaceSymbol>> symbols = future.get();
            if(symbols == null){
                logger.error("Something Wrong Occurs when Language Server Finding Symbol {}", query);
                return null;
            }
            if(symbols.isRight()){
                logger.info("Found {} WorkspaceSymbol Matched {}", symbols.getRight().size(), query);
                return symbols.getRight();
            }
            List<? extends SymbolInformation> symbolInformation = symbols.getLeft();
            logger.info("Found {} WorkspaceSymbol Matched {}", symbolInformation.size(), query);
            return symbolInformation;
        } catch (Exception e){
            logger.error("findSymbol error: {}", e.getMessage());
            return null;
        }
    }


    @Override
    // 获取调用链
    public List<String> getReferenceChain(String uri, String name){
        //        uri = UriUtil.formatURI(workspace, uri);
        //        System.out.println(uri);
        try{
            DocumentSymbol rootSymbol = getFunctionSymbol(uri, name);
            //            System.out.println(rootSymbol);
            String rootBody = getBody(uri, rootSymbol.getRange());
            Reference root = new Reference(uri, rootSymbol, rootBody);


            ReferenceTreeNode tree = new ReferenceTreeNode(root);
            Deque<ReferenceTreeNode> node = new ArrayDeque<>();
            node.addLast(tree);
            while(!node.isEmpty()){
                ReferenceTreeNode cur = node.removeFirst();
                String curUri = cur.getParent().getUri();
                String curName = cur.getParent().getDocument().getName();
                List<Reference> children = findReferences(curUri, curName);
                if(children == null || children.isEmpty() || children.size() == 1){
                    // 如果为空，则很有可能相关文件没有 didOpen，查找会丢失
                    // 如果为 1，说明整个项目只有他自己的定义，说明没有其他调用
                    continue;
                }
                for(Reference child: children){
                    if(child.getDocument().equals(cur.getParent().getDocument())){
                        continue;
                    }
                    ReferenceTreeNode childTree = new ReferenceTreeNode(child);
                    cur.getChildren().add(childTree);
                    node.addLast(childTree);
                }
            }
            List<List<ReferenceTreeNode.ReferenceInfo>> chains = tree.dfs();
            // 我想把它转化为 List<String> 的形式返回
            List<String> chainsStr = getChainsStr(chains);
            //            System.out.println(chains);
            logger.info("Found ReferenceChains:\n{}", chainsStr);
            return chainsStr;
        } catch (Exception e){
            logger.error("Get Reference Chains Error: {}", e.getMessage());
            return null;
        }
    }

    private static List<String> getChainsStr(List<List<ReferenceTreeNode.ReferenceInfo>> chains) {
        List<String> chainsStr = new ArrayList<>();
        for(List<ReferenceTreeNode.ReferenceInfo> chain: chains){
            StringBuilder chainStr = new StringBuilder();
            for(ReferenceTreeNode.ReferenceInfo info: chain){
                chainStr.append(info.toString());
                if(!chain.getLast().equals(info)) {
                    chainStr.append(" -> ");
                }
            }
            chainsStr.add(chainStr.toString());
        }
        return chainsStr;
    }


    // 转到定义
    public List<? extends Location> getDefinition(String uri, Position position){
        TextDocumentIdentifier id = new TextDocumentIdentifier(uri);
        DefinitionParams params = new DefinitionParams(id, position);

        try{
            // 发起请求
            CompletableFuture<Either<List<? extends Location>, List<? extends LocationLink>>> future = textDocumentService.definition(params);
            Either<List<? extends Location>, List<? extends LocationLink>> locations = future.get();
            return locations.getLeft();
        } catch (Exception e){
            logger.error("Get Definition Based on Position Error: {}", e.getMessage());
            return null;
        }
    }


    private Position calculatePosition(Position base, String body, String call){
        // call = "service.test(" 或整个 "service.test(userId)"
        int idx = body.indexOf(call);
        if (idx == -1){
            return null;
        }

        int line = 0, lastRn = -1;
        for (int i = 0; i <= idx; i++) {
            if (body.charAt(i) == '\n') {
                line++;
                lastRn = i;
            }
        }
        int character = idx - lastRn - 1;   // LSP 0-based，行内列的计算
        // 要加上方法体的起始行
        return new Position(base.getLine() + line, character);
    }


    @Override
    public List<Definition> getDefinition(String uri, String name, String call){
        //        uri = UriUtil.formatURI(workspace, uri);
        try{

            logger.info("Getting Definition {} in The Function {} of File {}", call, name, uri);

            // 获取调用 call 在当前 uri 的 Position
            DocumentSymbol symbol = getFunctionSymbol(uri, name);

            //            System.out.println(symbol);

            String body = getBody(uri, symbol.getRange());
            Position position = calculatePosition(symbol.getRange().getStart(), body, call);

            if(position == null){
                logger.warn("No Position Matched in {} of {}: {}", name, uri, call);
                return null;
            }
            // 转到定义
            List<? extends Location> locations = getDefinition(uri, position);

            // 封装
            List<Definition> definitions = new ArrayList<>();
            for(Location location: locations){
                String defineBody = getBody(location.getUri(), location.getRange());
                definitions.add(new Definition(call, location, defineBody));
            }

            logger.info("Found {} Definitions of {} in {}", definitions.size(), call, name);

            return definitions;
        } catch (Exception e){
            logger.error("Get Definition Error: {}", e.getMessage());
            return null;
        }
    }
}
