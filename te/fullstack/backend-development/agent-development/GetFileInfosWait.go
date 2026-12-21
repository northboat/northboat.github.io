func (p *genflowfile) GetFileInfosWait(ctx context.Context, fileIDs []string, seconds int, baseParams base.AIGCParams) (
    finishFiles, processingFiles map[string]function.MCPUserKnowledgeFile, err error) {

    finishFiles = make(map[string]function.MCPUserKnowledgeFile)
    processingFiles = make(map[string]function.MCPUserKnowledgeFile)
    // 实现等待逻辑
    waitFileIDs := fileIDs
    for i := 0; i < seconds; i++ {
        files, err := p.GetFileInfoMCP(ctx, waitFileIDs, baseParams)
        if err != nil {
            resource.LoggerService().Error(ctx, "GetFileInfoMCP error", logit.Error("err", err))
            return nil, nil, err
        }
        waitFileIDs = []string{}
        for _, file := range files {
            if file.Status != 1 {
                finishFiles[file.FileID] = file
                delete(processingFiles, file.FileID)
            } else {
                waitFileIDs = append(waitFileIDs, file.FileID)
                processingFiles[file.FileID] = file
            }
        }
        if len(waitFileIDs) == 0 {
            break
        }
        // 等待1秒
        time.Sleep(1 * time.Second)
    }

    return finishFiles, processingFiles, nil
}
