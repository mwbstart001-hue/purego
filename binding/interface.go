package binding

// SDContextInterface SD上下文接口
type SDContextInterface interface {
	LoadModelFromFile(modelPath, vaePath, taesdPath, loraModelDir string, schedule, rngType int) error
	Generate(prompt, negativePrompt string, cfgScale float32, sampleSteps, seed, batchCount, height, width int, controlCond string, controlStrength float32) ([]byte, error)
	Free()
}

// SDBindingInterface 绑定接口
type SDBindingInterface interface {
	NewContext(params SDParams) (SDContextInterface, error)
	Close()
}

// 确保实现了接口
var _ SDBindingInterface = (*SDBinding)(nil)
var _ SDContextInterface = (*SDContext)(nil)
