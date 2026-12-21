func (p *mcp) PPTPrepareMultiQuery(ctx context.Context, extraReq mcpprotocol.WenchainToolMakePPTOutlineReq,
    baseParams base.AIGCParams) ([]function.MCPUserKnowledgeFile, *ReqGenStream) {

    /*
        图片和文档混合，则图片解析txt 转bdjsonbos url 走文档生成
        多图片 则图片解析txt 转bdjsonbos url 走文档生成
        只有单图片，才可以走文本生成
    */
    reqGenStream := &ReqGenStream{}
    var fileInfo []function.MCPUserKnowledgeFile

    var fileInfoTmp []function.MCPUserKnowledgeFile
    reqGenStream.OutlineGenType = OutlineGenTypeCmd

    isInstruction := p.PPTModelOpenInstruction(ctx)
    if isInstruction {
        return fileInfo, reqGenStream
    }
    resource.LoggerService().Debug(ctx, "PPTPrepareMultiQuery",
        logit.AutoField("extraReq", extraReq))

    fileIDs := extraReq.FileIDs
    extDocMap := map[string]int{
        "doc":  1,
        "docx": 1,
        "pdf":  1,
        "ppt":  1,
        "pptx": 1,
        "xls":  1,
        "xlsx": 1,
        "txt":  1,
    }
    extImgMap := map[string]int{
        "jpg":  1,
        "png":  1,
        "jpeg": 1,
    }

    highPrioritySource := map[uint64]bool{
        1: true,
        mcpprotocol.ToolSourceWenchainWebSearchAbstract:    true,
        mcpprotocol.ToolSourceWenchainXueshuSearchAbstract: true,
    }

    // 非指令场景
    if len(fileIDs) > 0 {
        fileIDInfoList, ferr := p.GenflowfileService.GetFileInfoMCP(ctx, fileIDs, baseParams)
        if ferr != nil || len(fileIDInfoList) == 0 {
            resource.LoggerService().Warning(ctx, "PPTPrepare err",
                logit.AutoField("fileIDInfoList", fileIDInfoList),
                logit.Error("err", ferr))
            //文档或图片解析错误，降级为指令生成
            return fileInfo, reqGenStream
        }

        var extImgNum int
        for _, fileIDInfo := range fileIDInfoList {
            var isURL bool
            extWithDot := filepath.Ext(fileIDInfo.FileName)
            extNoDot := strings.TrimPrefix(extWithDot, ".")
            extNoDotTrim := strings.TrimSpace(extNoDot) // "x.doc" extDoc
            if extNoDotTrim == "" {
                isURL = true
            }
            extNoDotTrim = strings.ToLower(extNoDotTrim)
            _, extDocOk := extDocMap[extNoDotTrim]
            _, extImgOk := extImgMap[extNoDotTrim]
            if !extDocOk && !extImgOk && !isURL {
                continue
            }

            if extImgOk {
                //只解析一张图片
                if extImgNum >= 1 {
                    continue
                }
                extImgNum++
            }

            fileInfoTmp = append(fileInfoTmp, fileIDInfo)
        }
        //如果没有可用文档，降级为指令生成
        if len(fileInfoTmp) > 0 {
            var wkPPTOutlineFileMaxNum int
            if extImgNum == len(fileInfoTmp) && extImgNum == 1 {
                wkPPTOutlineFileMaxNum = 1 // 最大支持文件数
                reqGenStream.OutlineGenType = OutlineGenTypeImg
            } else {
                wkPPTOutlineFileMaxNum = 10 // 最大支持文件数
                reqGenStream.OutlineGenType = OutlineGenTypeDoc
            }

            var fileInfoLowPriority []function.MCPUserKnowledgeFile

            for _, fileIDInfoTmp := range fileInfoTmp {
                if highPrioritySource[fileIDInfoTmp.Source] {
                    fileInfo = append(fileInfo, fileIDInfoTmp)
                } else {
                    fileInfoLowPriority = append(fileInfoLowPriority, fileIDInfoTmp)
                }
            }
            if len(fileInfo) > 10 {
                fileInfo = fileInfo[:wkPPTOutlineFileMaxNum]
            } else {
                lackNum := wkPPTOutlineFileMaxNum - len(fileInfo)
                if lackNum > 0 {
                    for index, fileIDInfoLowPriority := range fileInfoLowPriority {
                        fileInfo = append(fileInfo, fileIDInfoLowPriority)
                        if index+1 == lackNum {
                            break
                        }
                    }
                }
            }

            var wg sync.WaitGroup
            for index, fileIDInfo := range fileInfo {
                // PPT需要使用新的解析格式，原BDJsonURL不再适用
                if len(fileIDInfo.BDJsonURL) > 0 {
                    continue
                }
                wg.Add(1)
                go func(fileIDInfo *function.MCPUserKnowledgeFile) {
                    defer wg.Done()
                    source := ""
                    resp, err := p.GenflowfileService.GetFileContentMCP(ctx, fileIDInfo.FileID, baseParams, source)
                    if err != nil {
                        resource.LoggerService().Warning(ctx, fmt.Sprintf("GetFileContentMCP error: %+v", err))
                        return
                    }
                    fileIDInfo.Abstract = resp.Abstract
                    fileIDInfo.BDJsonURL = resp.BDJsonURL
                }(&fileInfo[index])
            }
            wg.Wait()
        }
    }

    return fileInfo, reqGenStream
}
