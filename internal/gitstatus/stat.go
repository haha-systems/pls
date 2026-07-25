package gitstatus

import "os"

func osStatImpl(name string) (interface{ IsDir() bool }, error) {
	return os.Stat(name)
}
