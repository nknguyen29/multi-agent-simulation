package types

import (
	"fmt"
)

type agentToManager struct {
	AgentID string
	Action  string
	Pos     *Cell
	commOut chan managerToAgent
}

type managerToAgent struct {
	Valid    bool
	Map      [][]*Cell
	Resource CellType
}

type AgentManager struct {
	Map    *[][]*Cell
	messIn chan agentToManager
	Agents []*Agent
	Count  int
}

func NewAgentManager(Map [][]*Cell, messIn chan agentToManager, agents []*Agent) *AgentManager {
	return &AgentManager{Map: &Map, messIn: messIn, Agents: agents, Count: 0}
}

func (agMan *AgentManager) startResources() {
	for {
		request := <-agMan.messIn
		agMan.executeResources(request)
	}
}

func (agMan *AgentManager) GetAgent(id string) (int, *Agent) {
	for i, v := range agMan.Agents {
		if v.ID == id {
			return i, v
		}
	}
	return -1, nil
}

func (agMan *AgentManager) executeResources(request agentToManager) {
	fmt.Println("Plop")
	return
}

func (agMan *AgentManager) Start() {
	fmt.Println("Starting agent manager")
	//go agMan.startResources()
}
