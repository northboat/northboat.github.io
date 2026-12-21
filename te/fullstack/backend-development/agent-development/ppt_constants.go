const (
    RYPreviewJumpPathFormat = "bdwenku://wenku/operation?type=198&docId=%s&docTitle=%s"
    RYEditJumpFormat        = "bdwenku://wenku/operation?type=196&doc_id=%s&docType=ppt&title=%s"
    DeepChannelv2           = "wenku_na_genflow_v2"
    ChannelHarmonyGenflowV2 = "wenku_na_genflow_harmony"

    MakeHTMLPPTGenModeSSE      = "sse"
    MakeHTMLPPTGenModeOriginal = "original"
)

type RegisterPPT struct {
    FileID []string `json:"file_ids"`
}
type MakePPTRunInfo struct {
    ClientType     string `json:"client_type"`
    ChatIDHstr     string `json:"chat_id_hstr"`
    QueryIDHstr    string `json:"query_id_hstr"`
    UID            int    `json:"uid"`
    PPTTplID       string `json:"ppt_tpl_id"`
    PPTScene       string `json:"ppt_scene"`
    ShowDocID      string `json:"show_doc_id"`
    ShowStoreID    string `json:"show_store_id"`
    NeedHTML       bool   `json:"need_html"`
    PPTMode        string `json:"ppt_mode"`
    HTMLPPTGenMode string `json:"html_ppt_gen_mode"`
}

type SubmitResult struct {
    TaskID   string `json:"task_id"`
    IsStream bool   `json:"is_stream"`
}
type PPTJSONData struct {
    Title string `json:"title"`
    PPT   struct {
        Lang   string        `json:"lang"`
        TempNo int           `json:"tempNo"`
        Slide  []interface{} `json:"slide"`
    } `json:"ppt"`
    Command []interface{} `json:"command"`
}

type BDJSONPre struct {
    Slide string `json:"slide"`
}

type PPTRegFileInfo struct {
    FileID       string `json:"file_id"`
    URL          string `json:"url"`
    Size         int    `json:"size"`
    FileName     string `json:"file_name"`
    DocID        string `json:"doc_id"`
    TaskID       string `json:"task_id"`
    GenType      string `json:"gen_type"`
    CoverURL     string `json:"cover_url"`
    Bucket       string `json:"bucket"`
    BucketObject string `json:"bucket_object"`
    PPTLabel     string `json:"ppt_label"`
    Outline      string `json:"outline"`
    Title        string `json:"title"`
    ParentID     string `json:"parent_id"`
    BDJSONURL    string `json:"bdjson_url"`
}

type PPTSSEFileInfo struct {
    FileID    string         `json:"file_id"`
    DocID     string         `json:"doc_id_str"`
    GenType   string         `json:"gen_type"`
    CoverURLs []string       `json:"cover_urls"`
    Title     string         `json:"title"`
    PptLabel  PPTLabelDetail `json:"ppt_label"`
    Outline   string         `json:"outline"`
    FileSize  int            `json:"file_size"`
    Source    int            `json:"source"`
}

type PPTSSEHTMLInfo struct {
    FileID    string         `json:"file_id"`
    DocID     string         `json:"doc_id_str"`
    GenType   string         `json:"gen_type"`
    CoverURLs []string       `json:"cover_urls"`
    Title     string         `json:"title"`
    PptLabel  PPTLabelDetail `json:"ppt_label"`
    Outline   string         `json:"outline"`
    FileSize  int            `json:"file_size"`
    Source    uint64         `json:"source"`
}

type PPTHTMLSSEResult struct {
    HTMLSSEData *PPTHTMLSSEData `json:"html_sse_data,omitempty"`
}

type PPTHTMLSSEData struct {
    FileID      string `json:"file_id"`
    IsRunning   bool   `json:"is_running"`
    PageRunning bool   `json:"page_running"`
    Result      string `json:"result"`
    Index       int    `json:"index,omitempty"`
    Title       string `json:"title"`
}

type ModelLastReceivePPT struct {
    FileIDs []string `json:"file_ids"`
    Outline string   `json:"outline"`
}

type ModelReceivePPT struct {
    FileID  string   `json:"file_id"`
    DocID   string   `json:"doc_id"`
    Cover   []string `json:"cover"`
    GenType string   `json:"gen_type"`
    Title   string   `json:"title"`
}

type MakePPTExtra struct {
    UName          string `json:"uname"`
    UIP            string `json:"uip"`
    BaiduCuid      string `json:"baiducuid"`
    Cuid           string `json:"cuid"`
    NeedPPTHTML    bool   `json:"need_ppt_html"`
    PPTMode        string `json:"ppt_mode"`
    HTMLPPTGenMode string `json:"html_ppt_gen_mode"`
}
type MakePPTGFExtra struct {
    Layout              string `json:"layout" description:"生成ppt的布局类型1普通;2专业"`
    SpecialLayoutSwitch string `json:"special_layout_switch" description:"是否展示布局按钮 1展示 2不展示"`
    TplInfo             string `json:"tpl_info" description:"模版比例"`
    UploadURL           string `json:"upload_url" description:"上传模版的bos链接"`
    ThemeID             string `json:"theme_id" description:"模版主题ID"`
    BackGroundKey       string `json:"background_key" description:"用户上传背景图片BosKey"`
    LogoKey             string `json:"logo_key" description:"用户上传logo图片BosKey"`
    TplID               string `json:"tpl_id" description:"用户选择的模版ID"`
    TplType             string `json:"tpl_type" description:"用户选择的模版类型"`
}

const (
    TplTypeDefault = "default"
    TplTypeCustom  = "custom" // 用户自定义模版
    TplTypeLocal   = "local"  // 模版本地上传
)

// 布局模式
const (
    NormalLayout = 1 // 普通布局
    ProLayout    = 2 // 专业布局
)

// 特殊模版
const (
    LocalTPL     = "10001" //上传模版
    CustomizeTPL = "10000" //自定义模版
)

const (
    SingleToolMode = 4
    PCChannel      = "wenku_pc_genflow_v2"
)
