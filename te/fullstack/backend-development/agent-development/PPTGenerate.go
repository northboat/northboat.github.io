// PPTGenerate 生成PPT的函数，根据不同类型（命令、文档、图片）调用相应的处理方法
// ctx: 上下文对象，context.Context类型
// req: WordToMdParams类型，包含了需要转换为Markdown格式的文本信息和其他参数
// params: AIGCParams类型，包含了AIGC的一些基本参数，如channel等
// fileIDs: []string类型，包含了需要转换为Markdown格式的文件ID列表，可以为空
// 返回值：SSEStreamCh chan any类型，包含了生成的Markdown格式的流数据
//
//    error类型，如果发生错误则返回该错误
func (p *mcp) MakePPTOutline(ctx context.Context,
    req function.StrategyGeneralPPTSSEReq, extraReq mcpprotocol.WenchainToolMakePPTOutlineReq, params base.AIGCParams) (SSEStreamCh, error) {
    resource.LoggerService().Notice(ctx, "outline params",
        logit.AutoField("params", params),
        logit.AutoField("req", req),
        logit.AutoField("extraReq", extraReq),
    )

    req.MultiFiles = []function.PPTSSEMultiFiles{}
    if len(extraReq.AdditionQueryIDStr) > 0 {
        cipher := fcrypt.NewCipher()
        queryIDUint64, err := cipher.FcryptHstr2Id(extraReq.AdditionQueryIDStr)
        if err == nil && queryIDUint64 > 0 {
            req.QueryID = int(queryIDUint64)
        }
    }

    query := strings.TrimSuffix(strings.ToLower(extraReq.Query), "ppt")

    fileInfo, reqGenStream := p.PPTPrepareMultiQuery(ctx, extraReq, params)

    chatChan := make(chan any)
    outlineChan := make(chan any)
    go func() {
        defer func() {
            if recovery := recover(); recovery != nil {
                resource.LoggerService().Error(ctx, "pptpanic PPToutlineGenerate", logit.AutoField("recovery", recovery))
            }
        }()

        defer close(chatChan)
        defer close(outlineChan)

        //sula输出
        sulaRes := p.PPTOutlineToolTips(ctx, reqGenStream, query, params)
        chatChan <- sulaRes

        resource.LoggerService().Notice(ctx, "outline params",
            logit.AutoField("type", reqGenStream.OutlineGenType),
            logit.AutoField("fileInfo", fileInfo),
            logit.AutoField("params", params),
            logit.AutoField("req", req),
            logit.AutoField("extraReq", extraReq),
        )

        //参考内容上传bos

        wkPPTOutlineParams := WkPPTOutlineExtra{}
        wkPPTOutlineParams.Query = req.Query

        extraParamsReq := ExtraParamsReq{}

        if len(extraReq.UserInstruct) > 0 {
            extraParamsReq.UserInstruct = extraReq.UserInstruct
        }
        extraParamsReq.PPTType = extraReq.PPTType
        switch reqGenStream.OutlineGenType {
        case OutlineGenTypeCmd: //指令生成
            req.Query = extraReq.Query

            wkPPTOutlineParams.PptScene = WkPPTOutlinePptSceneInstruct2PPT
            wkPPTOutlineParams.ExtraParams = p.PPTExtraParamFormat(ctx, "", extraParamsReq)
        case OutlineGenTypeDoc: //文档生成（指令+文档生成）
            multiFiles := []function.PPTSSEMultiFiles{}
            for _, file := range fileInfo {
                ext := filepath.Ext(file.FileName)
                if len(ext) > 0 {
                    ext = ext[1:]
                }
                name := file.FileName
                if len(ext) == 0 {
                    name = file.FileName + ".txt"
                }
                multiFiles = append(multiFiles, function.PPTSSEMultiFiles{
                    Title:      name,
                    BosUrls:    []string{file.BDJsonURL},
                    DocType:    ext,
                    FileSource: int(file.Source),
                })
            }
            req.MultiFiles = multiFiles
            req.Query = extraReq.Query
            wkPPTOutlineParams.PptScene = WkPPTOutlinePptSceneDocument2PPT

            var pptMulParams = WkPPTOutlinePptMulParams
            if params.Channel == "wenku_na_genflow_v2" { // 文库na来源，兜底使用NA的ppt_mul_params
                pptMulParams = NAWKPPTOutlinePPTMulParams
            }
            if params.ModelChoice.ModelType == 4 && params.Channel == "wenku_na_genflow_v2" {
                var naExtraParam NAPPTOutlineExtraParams
                err := json.Unmarshal([]byte(params.Extra), &naExtraParam)
                if err != nil {
                    resource.LoggerService().Warning(ctx, "naExtraParam unmarshal err", logit.AutoField("extra", params.Extra),
                        logit.AutoField("err", err))
                } else {
                    if len(naExtraParam.PPTMulParams) > 0 {
                        resource.LoggerService().Notice(ctx, "hit easy_mount_mode")
                        pptMulParams = naExtraParam.PPTMulParams
                    } else {
                        resource.LoggerService().Notice(ctx, "hit complicated_mode, use default mulParams")
                        pptMulParams = NAWKPPTOutlinePPTMulParams
                    }
                    resource.LoggerService().Notice(ctx, "na_pptMulParams", logit.AutoField("params", pptMulParams))
                }
            }

            wkPPTOutlineParams.ExtraParams = p.PPTExtraParamFormat(ctx, pptMulParams, extraParamsReq)
        case OutlineGenTypeImg: // 图片生成
            var text string
            if len(fileInfo) > 0 {
                text = fileInfo[0].Abstract
            }
            wkPPTOutlineParams.PptScene = WkPPTOutlinePptSceneText2PPT
            wkPPTOutlineParams.Text = text
            wkPPTOutlineParams.ExtraParams = p.PPTExtraParamFormat(ctx, "", extraParamsReq)
        }

        referContentURL := p.PPTPrepareReferContent(ctx, extraReq, params)
        //参考资料
        extraReferenceData := []ExtraReferenceData{}
        if len(referContentURL) > 0 {
            //参考内容上传
            extraReferenceData = append(extraReferenceData, ExtraReferenceData{
                BosURLs: []string{referContentURL},
                //模型总结类的参考内容枚举值占位
                FileSource: 10000,
                DocType:    "json",
            })
        }
        wkPPTOutlineParams.ReferenceData = extraReferenceData
        req.Extra = wkPPTOutlineParams

        resource.LoggerService().Notice(ctx, "makepptoutline_req_strategyparams", logit.AutoField("req", req))

        generalServ := generalppt.NewPPTGeneralService()
        outlineChan, err := generalServ.PPTOutlineSSE(ctx, &req)
        if err != nil {
            resource.LoggerService().Error(ctx, "makepptoutline_req_streategyerr", logit.Error("error", err))
            protocol.ToolMonitor(ctx, protocol.ToolLogData{
                Channel:    params.Channel,
                ToolName:   mcpprotocol.ToolNameWenchainMakePPTOutline,
                ErrNo:      fmt.Sprintf("%d", funcerror.ErrorGenflowToolMakePPTOutlineReqStrategyFailed),
                ChatID:     params.ChatID,
                QueryID:    params.QueryID,
                ToolCallID: params.ToolCallID,
            })
            chatChan <- wkerror.New(funcerror.ErrorCodePPTOutline, funcerror.ErrorMsgPPTOutline)
            return
        }
        var title, outline string
        var submitModelFlag int
        for item := range outlineChan {
            if reflect.TypeOf(item).String() == "*wkerror.wkError" {
                submitModelFlag = 1
                if strings.Contains(item.(error).Error(), "80000001") && strings.Contains(item.(error).Error(), "risk_control") {
                    resource.LoggerService().Error(ctx, "PPTOutlineSSE hit risk", logit.AutoField("req", req), logit.Error("error", item.(error)))
                    protocol.ToolMonitor(ctx, protocol.ToolLogData{
                        Channel:    params.Channel,
                        ToolName:   mcpprotocol.ToolNameWenchainMakePPTOutline,
                        ErrNo:      fmt.Sprintf("%d", funcerror.ErrorGenflowToolMakePPTOutlineHitRisk),
                        ChatID:     params.ChatID,
                        QueryID:    params.QueryID,
                        ToolCallID: params.ToolCallID,
                    })

                    hitRiskRes := base.WenkuMCPSSEResponse{}
                    //TODO 风控命中后的toughtType
                    hitRiskRes.ResultType = base.ResultTypeThoughts
                    hitRiskRes.ThoughtType = ThoughtTypeMakePPTOutlineLoading
                    hitRiskRes.ChatID = req.ChatID
                    hitRiskRes.QueryID = req.QueryID
                    hitRiskRes.Flag = 1
                    hitRiskRes.NeedClearHistory = true
                    chatChan <- hitRiskRes
                    return
                }
                if strings.Contains(item.(error).Error(), "80000002") && strings.Contains(item.(error).Error(), "risk_control") {
                    resource.LoggerService().Error(ctx, "PPTOutlineSSE hit risk", logit.AutoField("req", req), logit.Error("error", item.(error)))
                    protocol.ToolMonitor(ctx, protocol.ToolLogData{
                        Channel:    params.Channel,
                        ToolName:   mcpprotocol.ToolNameWenchainMakePPTOutline,
                        ErrNo:      fmt.Sprintf("%d", funcerror.ErrorGenflowToolMakePPTOutlineHitRisk),
                        ChatID:     params.ChatID,
                        QueryID:    params.QueryID,
                        ToolCallID: params.ToolCallID,
                    })

                    hitRiskRes := base.WenkuMCPSSEResponse{}
                    //TODO 风控命中后的toughtType
                    hitRiskRes.ResultType = base.ResultTypeThoughts
                    hitRiskRes.ThoughtType = ThoughtTypeMakePPTOutlineLoading
                    hitRiskRes.ChatID = req.ChatID
                    hitRiskRes.QueryID = req.QueryID
                    hitRiskRes.Flag = 3
                    hitRiskRes.NeedClearHistory = true

                    chatChan <- hitRiskRes
                    return
                }

                //ppt大纲生成失败
                resource.LoggerService().Error(ctx, "PPTOutlineSSE gen error", logit.AutoField("req", req), logit.Error("error", item.(error)))
                protocol.ToolMonitor(ctx, protocol.ToolLogData{
                    Channel:    params.Channel,
                    ToolName:   mcpprotocol.ToolNameWenchainMakePPTOutline,
                    ErrNo:      fmt.Sprintf("%d", funcerror.ErrorGenflowToolMakePPTOutlineReqStrategyFailed),
                    ChatID:     params.ChatID,
                    QueryID:    params.QueryID,
                    ToolCallID: params.ToolCallID,
                })
                atomServiceErrNo := wkerror.E(funcerror.ErrorCodePPTOutline)
                e, ok := item.(wkerror.WKError)
                if ok {
                    atomServiceErrNo = e.Code()
                }
                chatChan <- wkerror.New(atomServiceErrNo, funcerror.ErrorMsgPPTOutline)
                return
            }

            if response, ok := item.(function.StrategyPPTOutlineSSEResp); ok {

                if len(response.Title) > 0 {
                    title = response.Title
                }
                if response.IsRunning && len(response.Result) == 0 {
                    resource.LoggerService().Debug(ctx, "IsRunningINFO", logit.AutoField("IsRunning", response.IsRunning), logit.AutoField("Result", response.Result))
                    continue
                }

                if response.IsRunning {
                    submitModelFlag = 2
                    outline += response.Result
                    PPTOutlineInfo := PPTOutlineFrame{
                        Title: title,
                        //markdown数据单针输出
                        Result: response.Result,
                        //bdjson数据累加输出
                        ResultBdjson:        p.PPTMarkdown2Bdjson(ctx, outline, uint64(req.ChatID)),
                        SpecialLayoutSwitch: response.SpecialLayoutSwitch,
                    }

                    var layoutExtraInfo LayoutflagInfo
                    err := json.Unmarshal([]byte(response.Layoutflag), &layoutExtraInfo)
                    if err == nil {
                        PPTOutlineInfo.LayoutFlag = layoutExtraInfo.LayoutFlag
                    } else {
                        resource.LoggerService().Error(ctx, "Unmarshal Layoutflag error", logit.AutoField("response", response), logit.Error("error", err))
                    }

                    PPTOutlineInfoByte, err := json.Marshal(PPTOutlineInfo)

                    if err != nil {
                        resource.LoggerService().Error(ctx, "MultiQueryMd outline gen error", logit.AutoField("req", req), logit.Error("error", err))
                        chatChan <- wkerror.New(funcerror.ErrorCodeJSONError, funcerror.ErrorMsgJSONError)
                        return
                    }
                    sseRes := base.WenkuMCPSSEResponse{}
                    sseRes.ResultType = base.ResultTypeThoughts
                    sseRes.ThoughtType = ThoughtTypeMakePPTOutlineLoading
                    sseRes.Result = string(PPTOutlineInfoByte)
                    sseRes.ChatID = req.ChatID
                    sseRes.QueryID = req.QueryID
                    sseRes.Flag = response.Flag
                    sseRes.NeedClearHistory = response.NeedClearHistory
                    chatChan <- sseRes
                } else {
                    resource.LoggerService().Debug(ctx, "IsRunningINFO", logit.AutoField("IsRunning", response.IsRunning))
                    PPTOutlineInfo := PPTTitleOutlineInfo{
                        Title:   title,
                        Outline: outline,
                        Query:   req.Query,
                    }
                    PPTOutlineInfoByte, _ := json.Marshal(PPTOutlineInfo)
                    lastRes := base.WenkuMCPSSEResponse{}
                    lastRes.ResultType = base.ResultTypeOutput
                    lastRes.ThoughtType = ThoughtTypeMakePPTOutlineEnd
                    lastRes.IsEnd = true
                    lastRes.Result = string(PPTOutlineInfoByte)
                    lastRes.ChatID = req.ChatID
                    lastRes.QueryID = req.QueryID

                    chatChan <- lastRes
                    protocol.ToolMonitor(ctx, protocol.ToolLogData{
                        Channel:    params.Channel,
                        ToolName:   mcpprotocol.ToolNameWenchainMakePPTOutline,
                        ErrNo:      fmt.Sprintf("%d", funcerror.ErrorGenflowToolSucc),
                        ChatID:     params.ChatID,
                        QueryID:    params.QueryID,
                        ToolCallID: params.ToolCallID,
                    })
                    submitModelFlag = 3
                }
            }
        }

        resource.LoggerService().Notice(ctx, "makepptoutline submitModelFlag", logit.AutoField("submitModelFlag", submitModelFlag))
        if submitModelFlag == 0 {
            resource.LoggerService().Error(ctx, "makepptoutline outlineChan empty", logit.Error("error", err))
            chatChan <- wkerror.New(funcerror.ErrorCodePPTOutline, funcerror.ErrorMsgPPTOutline)
        }
    }()

    return chatChan, nil
}
