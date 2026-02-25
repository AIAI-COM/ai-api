package relay

import (
	"strconv"

	"ai-api/constant"
	"ai-api/relay/channel"
	"ai-api/relay/channel/ali"
	"ai-api/relay/channel/aws"
	"ai-api/relay/channel/baidu"
	"ai-api/relay/channel/baidu_v2"
	"ai-api/relay/channel/claude"
	"ai-api/relay/channel/cloudflare"
	"ai-api/relay/channel/codex"
	"ai-api/relay/channel/cohere"
	"ai-api/relay/channel/coze"
	"ai-api/relay/channel/deepseek"
	"ai-api/relay/channel/dify"
	"ai-api/relay/channel/gemini"
	"ai-api/relay/channel/jimeng"
	"ai-api/relay/channel/jina"
	"ai-api/relay/channel/minimax"
	"ai-api/relay/channel/mistral"
	"ai-api/relay/channel/mokaai"
	"ai-api/relay/channel/moonshot"
	"ai-api/relay/channel/ollama"
	"ai-api/relay/channel/openai"
	"ai-api/relay/channel/palm"
	"ai-api/relay/channel/perplexity"
	"ai-api/relay/channel/replicate"
	"ai-api/relay/channel/siliconflow"
	"ai-api/relay/channel/submodel"
	taskali "ai-api/relay/channel/task/ali"
	taskdoubao "ai-api/relay/channel/task/doubao"
	taskGemini "ai-api/relay/channel/task/gemini"
	"ai-api/relay/channel/task/hailuo"
	taskjimeng "ai-api/relay/channel/task/jimeng"
	"ai-api/relay/channel/task/kling"
	tasksora "ai-api/relay/channel/task/sora"
	"ai-api/relay/channel/task/suno"
	taskvertex "ai-api/relay/channel/task/vertex"
	taskVidu "ai-api/relay/channel/task/vidu"
	"ai-api/relay/channel/tencent"
	"ai-api/relay/channel/vertex"
	"ai-api/relay/channel/volcengine"
	"ai-api/relay/channel/xai"
	"ai-api/relay/channel/xunfei"
	"ai-api/relay/channel/zhipu"
	"ai-api/relay/channel/zhipu_4v"
	"github.com/gin-gonic/gin"
)

func GetAdaptor(apiType int) channel.Adaptor {
	switch apiType {
	case constant.APITypeAli:
		return &ali.Adaptor{}
	case constant.APITypeAnthropic:
		return &claude.Adaptor{}
	case constant.APITypeBaidu:
		return &baidu.Adaptor{}
	case constant.APITypeGemini:
		return &gemini.Adaptor{}
	case constant.APITypeOpenAI:
		return &openai.Adaptor{}
	case constant.APITypePaLM:
		return &palm.Adaptor{}
	case constant.APITypeTencent:
		return &tencent.Adaptor{}
	case constant.APITypeXunfei:
		return &xunfei.Adaptor{}
	case constant.APITypeZhipu:
		return &zhipu.Adaptor{}
	case constant.APITypeZhipuV4:
		return &zhipu_4v.Adaptor{}
	case constant.APITypeOllama:
		return &ollama.Adaptor{}
	case constant.APITypePerplexity:
		return &perplexity.Adaptor{}
	case constant.APITypeAws:
		return &aws.Adaptor{}
	case constant.APITypeCohere:
		return &cohere.Adaptor{}
	case constant.APITypeDify:
		return &dify.Adaptor{}
	case constant.APITypeJina:
		return &jina.Adaptor{}
	case constant.APITypeCloudflare:
		return &cloudflare.Adaptor{}
	case constant.APITypeSiliconFlow:
		return &siliconflow.Adaptor{}
	case constant.APITypeVertexAi:
		return &vertex.Adaptor{}
	case constant.APITypeMistral:
		return &mistral.Adaptor{}
	case constant.APITypeDeepSeek:
		return &deepseek.Adaptor{}
	case constant.APITypeMokaAI:
		return &mokaai.Adaptor{}
	case constant.APITypeVolcEngine:
		return &volcengine.Adaptor{}
	case constant.APITypeBaiduV2:
		return &baidu_v2.Adaptor{}
	case constant.APITypeOpenRouter:
		return &openai.Adaptor{}
	case constant.APITypeXinference:
		return &openai.Adaptor{}
	case constant.APITypeXai:
		return &xai.Adaptor{}
	case constant.APITypeCoze:
		return &coze.Adaptor{}
	case constant.APITypeJimeng:
		return &jimeng.Adaptor{}
	case constant.APITypeMoonshot:
		return &moonshot.Adaptor{} // Moonshot uses Claude API
	case constant.APITypeSubmodel:
		return &submodel.Adaptor{}
	case constant.APITypeMiniMax:
		return &minimax.Adaptor{}
	case constant.APITypeReplicate:
		return &replicate.Adaptor{}
	case constant.APITypeCodex:
		return &codex.Adaptor{}
	}
	return nil
}

func GetTaskPlatform(c *gin.Context) constant.TaskPlatform {
	channelType := c.GetInt("channel_type")
	if channelType > 0 {
		return constant.TaskPlatform(strconv.Itoa(channelType))
	}
	return constant.TaskPlatform(c.GetString("platform"))
}

func GetTaskAdaptor(platform constant.TaskPlatform) channel.TaskAdaptor {
	switch platform {
	//case constant.APITypeAIProxyLibrary:
	//	return &aiproxy.Adaptor{}
	case constant.TaskPlatformSuno:
		return &suno.TaskAdaptor{}
	}
	if channelType, err := strconv.ParseInt(string(platform), 10, 64); err == nil {
		switch channelType {
		case constant.ChannelTypeAli:
			return &taskali.TaskAdaptor{}
		case constant.ChannelTypeKling:
			return &kling.TaskAdaptor{}
		case constant.ChannelTypeJimeng:
			return &taskjimeng.TaskAdaptor{}
		case constant.ChannelTypeVertexAi:
			return &taskvertex.TaskAdaptor{}
		case constant.ChannelTypeVidu:
			return &taskVidu.TaskAdaptor{}
		case constant.ChannelTypeDoubaoVideo, constant.ChannelTypeVolcEngine:
			return &taskdoubao.TaskAdaptor{}
		case constant.ChannelTypeSora, constant.ChannelTypeOpenAI:
			return &tasksora.TaskAdaptor{}
		case constant.ChannelTypeGemini:
			return &taskGemini.TaskAdaptor{}
		case constant.ChannelTypeMiniMax:
			return &hailuo.TaskAdaptor{}
		}
	}
	return nil
}
