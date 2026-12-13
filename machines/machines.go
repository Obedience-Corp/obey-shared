package machines

// CurrentVersion is the schema version of machines.yaml this package reads.
const CurrentVersion = 1

// LocalMachineID is the reserved id for the current machine. It is never
// stored in machines.yaml.
const LocalMachineID = "local"

const (
	AuthTailscaleSSH = "tailscale-ssh"
	AuthSSHAgent     = "ssh-agent"
	AuthSSHPassword  = "ssh-password"
)

type File struct {
	Version  int       `yaml:"version"`
	Machines []Machine `yaml:"machines"`
}

type Machine struct {
	ID           string `yaml:"id"`
	Label        string `yaml:"label"`
	Host         string `yaml:"host"`
	AuthMethod   string `yaml:"auth_method"`
	SSHUser      string `yaml:"ssh_user,omitempty"`
	IdentityFile string `yaml:"identity_file,omitempty"`
}

// Lookup resolves id. "" and LocalMachineID mean the current machine and
// return (nil, true, true). An unknown id returns (nil, false, false).
func (f *File) Lookup(id string) (m *Machine, isLocal bool, found bool) {
	if id == "" || id == LocalMachineID {
		return nil, true, true
	}
	for i := range f.Machines {
		if f.Machines[i].ID == id {
			return &f.Machines[i], false, true
		}
	}
	return nil, false, false
}
