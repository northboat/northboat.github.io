/**
 * 接收 Language Server 的返回并做出反应
 * 职责:此类是语言服务器(Language Server)所有主动推送消息的接收终点
 * LSP(Language Server Protocol)是一个双向协议，当服务器有信息要通知客户端时，client将收到Diagnostics
 * 回调机制: 此类持有其父级{@link LanguageServerService}的引用，用于解锁，在收到诊断信息时，能够回调上层服务，完成异步工作流
 */
@Setter
@Component
public class LanguageServerClient implements LanguageClient {

    private static final Logger logger = LogManager.getLogger(LanguageServerClient.class.getName());
    private final LanguageServerService languageServerService;


    public LanguageServerClient(LanguageServerService languageServerService) {
        this.languageServerService = languageServerService;
    }


    // =====================================================================================
    // Section 1: 核心通信与诊断 (Core Communication & Diagnostics)
    // 这些是任何LSP客户端实现中最基本和最重要的方法。
    // =====================================================================================


    /**
     * LSP Method: {@code telemetry/event}
     * 作用: 服务器向客户端发送遥测数据或事件，通常用于收集使用情况统计或性能指标
     * 实现: 在我们的场景中，我们只记录接收到的遥测事件以供调试
     * 在生产环境中，可以根据需要将这些数据转发到专门的监控系统
     *
     * @param object 遥测数据，通常是一个JSON对象
     */
    @Override
    public void telemetryEvent(Object object) {
        logger.info("收到遥测事件: {}", object);
    }

    /**
     * LSP Method: {@code textDocument/publishDiagnostics}
     * 作用: 服务器使用此通知向客户端推送指定文档的诊断信息（如编译错误、警告、语法提示）
     * 这是LSP提供“红色波浪线”功能的核心
     * 实现: 这是我们架构中最重要的回调方法。当收到诊断信息时，我们不直接处理它
     * 而是立即调用{@link LanguageServerService#completeFuture(String uri)}
     * 这将完成之前在LspService中为该文档创建的{@code CompletableFuture}，从而让等待诊断结果的API调用可以继续执行
     *
     * 参数 Diagnostics 包含文档URI和诊断信息列表的参数对象
     */
    @Override
    public void publishDiagnostics(PublishDiagnosticsParams diagnostics) {
        logger.info("收到诊断信息 for URI: {}", diagnostics.getUri());
        // 打印一下诊断信息
//        for(Diagnostic diagnostic : diagnostics.getDiagnostics()) {
//            logger.info(diagnostic.toString());
//        }
        logger.info("File {} Opened", diagnostics.getUri());
        // 通知 Language Service 诊断已完成
        this.languageServerService.completeFuture(diagnostics.getUri());
    }

    /**
     * LSP Method: {@code window/logMessage}
     * 作用: 服务器请求客户端记录一条日志消息。这是一种让服务器日志显示在客户端日志系统中的标准方式
     * 对于调试服务器行为非常有用
     * 实现: 将服务器的消息类型(Error, Warning, Info)映射到自己的Log4j日志级别并记录下来，这使得服务器日志和客户端日志可以统一查看
     *
     * @param message 包含消息类型和内容的参数对象
     */
    @Override
    public void logMessage(MessageParams message) {
        switch (message.getType()) {
            case Error:
                logger.error("[Server Log]: {}", message.getMessage());
                break;
            case Warning:
                logger.warn("[Server Log]: {}", message.getMessage());
                break;
            case Info:
            case Log:
            default:
                logger.info("[Server Log]: {}", message.getMessage());
                break;
        }
    }

    // =====================================================================================
    // Section 2: 用户交互 (User Interaction)
    // 这些方法用于服务器需要与最终用户进行交互的场景。在无头客户端中，我们记录这些请求但不行动
    // =====================================================================================


    @Override
    public void showMessage(MessageParams params) {
        logger.info("[Server ShowMessage] [{}]: {}", params.getType(), params.getMessage());
    }


    @Override
    public CompletableFuture<MessageActionItem> showMessageRequest(ShowMessageRequestParams requestParams) {
        logger.warn("[Server ShowMessageRequest]: {}. 由于是无头客户端，将不采取行动并立即返回 null", requestParams.getMessage());
        return CompletableFuture.completedFuture(null);
    }




    // =====================================================================================
    // Section 3: 工作区管理 (Workspace Management)
    // 这些方法涉及对客户端工作区的修改或查询
    // =====================================================================================

    /**
     * LSP Method: {@code workspace/applyEdit}
     * 作用: 服务器请求客户端对工作区中的一个或多个文件应用一组文本编辑
     * 这是实现“代码重构”、“快速修复”等功能的关键
     * 实现: 这是一个非常重要的方法。一个全功能的客户端会在这里修改其管理的文档内容
     * 在我们的无头API服务器场景中，我们可以选择
     * 1. 尝试将这些更改应用到我们内存中的虚拟文件系统
     * 2. (当前选择) 简单地接受编辑请求，并假设它已成功
     * 我们记录请求的详细信息，并返回一个表示“编辑已成功应用”的响应
     * 这让服务器可以继续执行后续操作
     *
     * @param params 包含要应用的编辑内容的请求
     * @return 一个包含布尔值{@code applied}的Future，表示编辑是否被应用
     */
    @Override
    public CompletableFuture<ApplyWorkspaceEditResponse> applyEdit(ApplyWorkspaceEditParams params) {
        logger.info("服务器请求应用工作区编辑: {}", params.getLabel());
        // 在此可以添加逻辑来实际修改内存中的文件
        // ...
        // 无论如何，我们都向服务器报告编辑已成功应用。
        return CompletableFuture.completedFuture(new ApplyWorkspaceEditResponse(true));
    }

    /**
     * LSP Method: {@code workspace/configuration}
     * 作用: 服务器在运行时向客户端请求特定的配置项。例如，JDT-LS可能会询问Java的运行时路径或格式化设置
     * 实现: 客户端负责提供这些配置。在我们的实现中，我们可以返回一个预设的、空的或从外部配置文件加载的配置列表
     * 返回一个空的列表是安全默认选项，表示所有配置都使用服务器的默认值
     *
     * @param configurationParams 包含服务器请求的配置项
     * @return 一个包含配置值列表的Future
     */
    @Override
    public CompletableFuture<List<Object>> configuration(ConfigurationParams configurationParams) {
        logger.debug("服务器请求配置项: {}", configurationParams.getItems());
        // 返回一个空列表作为默认值，表示没有客户端特定的配置。
        return CompletableFuture.completedFuture(Collections.emptyList());
    }

    /**
     * LSP Method: {@code workspace/workspaceFolders}
     * 作用: 服务器查询客户端当前打开的工作区文件夹列表。这在多根(multi-root)工作区中非常重要
     * 实现: 我们的服务在启动时通常会定义一个虚拟的根目录。我们可以返回这个根目录
     * 或者如果没有明确的工作区概念，则返回一个空列表
     *
     * @return 一个包含工作区文件夹列表的Future
     */
    @Override
    public CompletableFuture<List<WorkspaceFolder>> workspaceFolders() {
        logger.debug("服务器请求工作区文件夹列表");
        // 在我们的简单模型中，可以返回null或空列表。
        return CompletableFuture.completedFuture(Collections.emptyList());
    }


    // =====================================================================================
    // Section 4: 动态能力注册 (Dynamic Capability Registration)
    // 这些方法允许服务器在运行时动态地启用或禁用客户端的某些功能。
    // =====================================================================================

    /**
     * LSP Method: {@code client/registerCapability}
     * 作用: 服务器通知客户端，它希望为某个LSP功能动态注册提供者。例如，服务器可能在检测到某个项目文件后才决定要提供代码诊断功能
     * 实现: 一个复杂的客户端会在这里更新其内部状态，以响应该注册
     * 在我们的场景中，我们只需记录此请求并返回成功即可
     *
     * @param params 包含要注册的功能及其选项
     * @return 一个表示操作完成的Future
     */
    @Override
    public CompletableFuture<Void> registerCapability(RegistrationParams params) {
        logger.info("服务器请求动态注册能力: {}", params.getRegistrations());
        return CompletableFuture.completedFuture(null);
    }

    /**
     * LSP Method: {@code client/unregisterCapability}
     * 作用: 服务器通知客户端，它希望撤销之前动态注册的某个功能
     * 实现: 记录请求并返回成功
     *
     * @param params 包含要撤销注册的功能
     * @return 一个表示操作完成的Future
     */
    @Override
    public CompletableFuture<Void> unregisterCapability(UnregistrationParams params) {
        logger.info("服务器请求动态撤销注册能力: {}", params.getUnregisterations());
        return CompletableFuture.completedFuture(null);
    }
}
