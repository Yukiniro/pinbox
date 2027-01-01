package ui

import "github.com/egoist/mygo"

// FolderPicker chooses a directory. Tests inject a stub so they never open
// a native dialog.
type FolderPicker interface {
	PickDirectory(title string) (string, error)
}

// NativePicker uses MyGo's directory dialog.
type NativePicker struct {
	Parent *mygo.Window
}

// PickDirectory asks the user for a folder. An empty path means cancel.
func (p *NativePicker) PickDirectory(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:            p.Parent,
		Title:             title,
		Directory:         true,
		CreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// ScriptedPicker returns queued paths. Tests use it to drive 新建/打开.
type ScriptedPicker struct {
	Paths []string
	Err   error
}

// PickDirectory pops the next scripted path.
func (p *ScriptedPicker) PickDirectory(string) (string, error) {
	if p.Err != nil {
		return "", p.Err
	}
	if len(p.Paths) == 0 {
		return "", nil
	}
	path := p.Paths[0]
	p.Paths = p.Paths[1:]
	return path, nil
}
