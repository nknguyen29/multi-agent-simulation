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
	switch request.Action {
	case "leave":
		i, agent := agMan.GetAgent(request.AgentID)
		if agent == nil {
			return
		}
		if agent.FriendGroup != nil {
			for y, friend := range agent.FriendGroup.Members {
				if friend.ID == agent.ID {
					agent.FriendGroup.Members = append(agent.FriendGroup.Members[:y], agent.FriendGroup.Members[y+1:]...)
				}

			}
		}
		agMan.Agents = append(agMan.Agents[:i], agMan.Agents[i+1:]...)
		fmt.Println("\033[0m", agent.ID, "\033[32mas left the party, there are\033[0m", len(agMan.Agents), "\033[32mstudents left\033[0m.")
	case "leaveNoFriends":
		i, agent := agMan.GetAgent(request.AgentID)
		if agent == nil {
			return
		}
		agMan.Agents = append(agMan.Agents[:i], agMan.Agents[i+1:]...)
		fmt.Println("\033[0m", agent.ID, "\033[31mhas no friends left, he left, there are\033[0m", len(agMan.Agents), "\033[31mstudents left\033[0m.")
	}
}

func (agMan *AgentManager) Start() {
	fmt.Println("Starting agent manager")
	go agMan.startResources()
}
