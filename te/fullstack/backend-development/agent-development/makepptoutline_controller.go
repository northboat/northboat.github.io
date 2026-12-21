// NewMakePPTOutlineCallFunc 函数返回一个types.ToolHandler类型的函数，用于处理请求并返回响应
func NewMakePPTOutlineCallFunc() http.Handler {
    return mcpapibasecontrol.NewWcHandle(func() mcpapibasecontrol.Controller {
        return &makepptoutlineCallFunc{
            apiService: mcp.NewSerMcp(),
        }
    })
}

// OnInit 方法用于在请求处理前初始化中间件。
func (u *makepptoutlineCallFunc) Init(ctx context.Context, q *http.Request, params []byte) error {
    if err := protocol.VerifyAndUnmarshal(params, &u.makepptoutlineReq); err != nil {
        return err
    }

    return nil
}

// InitBase 初始化基础控制器，将基础控制器传入函数中
// 参数：b *mcpapibasecontrol.BaseController - 基础控制器指针
func (u *makepptoutlineCallFunc) InitBase(b *mcpapibasecontrol.BaseController) {
    u.base = b
    if u.base == nil {
        return
    }
    u.base.OuterName = mcpapibasecontrol.OuterWcSSE
    u.base.Logger = resource.LoggerService()
}

// OnExecute OnExecute 在执行时调用，处理请求并返回响应
// ctx context.Context 上下文信息，包含了请求的基本信息和超时设置等
// req *protocol.CallToolRequest 调用工具的请求参数，包含了工具名称、参数等信息
// 返回值 res *mcpprotocol.WenchainToolCommonResponse 工具的响应结果，包含了错误码、错误信息、结果等信息
// 返回值 err error 如果发生错误则返回错误信息，否则返回nil
func (u *makepptoutlineCallFunc) OnExecute(ctx context.Context, rw http.ResponseWriter, q *http.Request) {
    // params := function.StrategyGeneralPPTSSEReq{}

    jsonData, _ := json.Marshal(u.makepptoutlineReq)

    var extra mcp.MakePPTExtra
    _ = sonic.Unmarshal(u.base.CommonParam.Extra, &extra)
    var chatChan mcp.SSEStreamCh
    var err error
    // 先只有htmlppt切换成pptAgent
    if extra.PPTMode == "html" {
        params := pptagent.PptAgentSSEReq{}
        _ = json.Unmarshal(jsonData, &params)

        params.ClientIP = ""
        logIDField := logit.FindLogIDField(ctx)
        params.LogID = logIDField.Value().(string)
        params.UserID = u.base.CommonParam.UserID
        channelRules := channel.GetRulesByChannel(ctx, u.base.CommonParam.Channel)
        params.ClientType = channelRules.ClientType
        params.QueryID = u.base.CommonParam.QueryID
        params.ChatID = u.base.CommonParam.ChatID
        params.Channel = u.base.CommonParam.Channel
        params.PPTMode = extra.PPTMode

        chatChan, err = u.apiService.PptAgentOutline(ctx, params, u.makepptoutlineReq, u.base.CommonParam)
    } else {
        params := function.StrategyGeneralPPTSSEReq{}
        _ = json.Unmarshal(jsonData, &params)

        params.ClientIP = ""
        logIDField := logit.FindLogIDField(ctx)
        params.LogID = logIDField.Value().(string)
        params.UserID = u.base.CommonParam.UserID
        channelRules := channel.GetRulesByChannel(ctx, u.base.CommonParam.Channel)
        params.ClientType = channelRules.ClientType
        params.QueryID = u.base.CommonParam.QueryID
        params.ChatID = u.base.CommonParam.ChatID
        params.Channel = u.base.CommonParam.Channel

        chatChan, err = u.apiService.MakePPTOutline(ctx, params, u.makepptoutlineReq, u.base.CommonParam)
    }
    if err != nil {
        u.base.ErrCh() <- base.Resp{Errno: -1, ErrMsg: err.Error()}
        return
    }

    var outputFrame OutputFrame
    for item := range chatChan {
        if reflect.TypeOf(item).String() == "*wkerror.wkError" {
            u.base.ErrCh() <- item
            outputFrame.Fail++
            break
        }
        outputFrame.Success++
        u.base.OutCh() <- item
    }
    resource.LoggerService().Notice(ctx, "pptoutlineOutPut", logit.AutoField("queryId", u.base.CommonParam.QueryID), logit.AutoField("item", outputFrame))
    return
}
