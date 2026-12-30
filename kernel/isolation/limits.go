package isolation

const (
	MaxNamespaces            = 16
	MaxProcessesPerNamespace = 32
)

type Limits struct {
	MaxProcesses        uint32
	MaxOpenFiles        uint32
	MaxMemory           uint64
	MaxPacketsPerSecond uint32
}

type Namespace struct {
	ID           uint32
	Limits       Limits
	Processes    [MaxProcessesPerNamespace]uint64
	ProcessCount int
	Used         bool
}

var namespaces [MaxNamespaces]Namespace

func CreateNamespace(id uint32, limits Limits) bool {
	for i := 0; i < MaxNamespaces; i++ {
		if namespaces[i].Used && namespaces[i].ID == id {
			return false
		}
	}
	for i := 0; i < MaxNamespaces; i++ {
		if !namespaces[i].Used {
			namespaces[i] = Namespace{ID: id, Limits: limits, Used: true}
			return true
		}
	}
	return false
}

func AddProcess(id uint32, pid uint64) bool {
	for i := 0; i < MaxNamespaces; i++ {
		if !namespaces[i].Used || namespaces[i].ID != id {
			continue
		}
		if namespaces[i].ProcessCount >= MaxProcessesPerNamespace {
			return false
		}
		if namespaces[i].Limits.MaxProcesses != 0 && uint32(namespaces[i].ProcessCount) >= namespaces[i].Limits.MaxProcesses {
			return false
		}
		namespaces[i].Processes[namespaces[i].ProcessCount] = pid
		namespaces[i].ProcessCount++
		return true
	}
	return false
}

func RemoveProcess(id uint32, pid uint64) bool {
	for i := 0; i < MaxNamespaces; i++ {
		if !namespaces[i].Used || namespaces[i].ID != id {
			continue
		}
		for j := 0; j < namespaces[i].ProcessCount; j++ {
			if namespaces[i].Processes[j] != pid {
				continue
			}
			for k := j + 1; k < namespaces[i].ProcessCount; k++ {
				namespaces[i].Processes[k-1] = namespaces[i].Processes[k]
			}
			namespaces[i].ProcessCount--
			return true
		}
	}
	return false
}

func CountProcesses(id uint32) int {
	for i := 0; i < MaxNamespaces; i++ {
		if namespaces[i].Used && namespaces[i].ID == id {
			return namespaces[i].ProcessCount
		}
	}
	return -1
}
