/*

Windows

go mod init FastCGITester

go mod tidy

go build -ldflags "-H windowsgui" -o FastCGITester.exe FastCGITester.go

.\FastCGITester.exe

Linux

go mod init FastCGITester

go mod tidy

go build -o FastCGITester.exe FastCGITester.go

./FastCGITester.exe

./FastCGITester.exe > /dev/null 2>&1 &

*/

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"golang.org/x/sys/windows" // On Linux, disable this line

	"github.com/tomasen/fcgi_client"
	"github.com/zserge/lorca"
)

type Parameter struct {
	ID             string
	Description    string
	ExecutableFile string
	Host           string
	Port           string
	ScriptFile     string
	Argument01     string
	Argument02     string
	Argument03     string
	Argument04     string
	Argument05     string
}

var parameters []Parameter

func (p *Parameter) Create() {
	parameters = append(parameters, *p)
}

func (p *Parameter) Delete() bool {
	for i, item := range parameters {
		if item.ID == p.ID {
			parameters = append(parameters[:i], parameters[i+1:]...)
			return true
		}
	}
	return false
}

func (p *Parameter) Read() bool {
	for _, item := range parameters {
		if item.ID == p.ID {
			p.Description = item.Description
			p.ExecutableFile = item.ExecutableFile
			p.Host = item.Host
			p.Port = item.Port
			p.ScriptFile = item.ScriptFile
			p.Argument01 = item.Argument01
			p.Argument02 = item.Argument02
			p.Argument03 = item.Argument03
			p.Argument04 = item.Argument04
			p.Argument05 = item.Argument05
			return true
		}
	}
	return false
}

func (p *Parameter) Update() bool {
	for i, item := range parameters {
		if item.ID == p.ID {
			parameters[i].Description = p.Description
			parameters[i].ExecutableFile = p.ExecutableFile
			parameters[i].Host = p.Host
			parameters[i].Port = p.Port
			parameters[i].ScriptFile = p.ScriptFile
			parameters[i].Argument01 = p.Argument01
			parameters[i].Argument02 = p.Argument02
			parameters[i].Argument03 = p.Argument03
			parameters[i].Argument04 = p.Argument04
			parameters[i].Argument05 = p.Argument05
			return true
		}
	}
	return false
}

type FileServer struct {
	ID        string
	Pattern   string
	Directory string
}

var fileServer []FileServer

const (
	COLUMNS_TOTAL_PARAMETERS = 11
)

var (
	browser        lorca.UI
	currentCmd     *exec.Cmd
	proxyHost      *string
	proxyPort      *string
	selectedColumn int
	selectedRow    int
	window         fyne.Window
)

func basePath() string {
	dir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		log.Fatal(err.Error())
	}
	return dir
}

func closeBrowser() {
	if browser != nil {
		browser.Close()
	}
}

func dirDialog(w *widget.Entry) {
	d := dialog.NewFolderOpen(func(list fyne.ListableURI, err error) {
		if err == nil && list != nil {
			w.SetText(list.Path())
		}
	}, window)
	d.Show()
}

func fileDialog(w *widget.Entry) {
	d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err == nil && reader != nil {
			w.SetText(reader.URI().Path())
		}
	}, window)
	d.Show()
}

func isValidDir(dir string) bool {
	if len(strings.Trim(dir, " ")) == 0 {
		return false
	}
	info, err := os.Stat(dir)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func isValidPattern(pattern string) bool {
	if len(strings.Trim(pattern, " ")) < 3 {
		return false
	}
	if !strings.HasPrefix(pattern, "/") || !strings.HasSuffix(pattern, "/") {
		return false
	}
	if strings.Contains(pattern, " ") {
		return false
	}
	conteudo := strings.Trim(pattern, "/")
	if len(conteudo) == 0 {
		return false
	}
	return true
}

func loadFileServer() {
	filename := filepath.Join(basePath(), "data", "fileserver.json")
	_, err := os.Stat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			newFile, _ := os.Create(filename)
			newFile.WriteString(`[
				{"ID": "1", "Pattern": "", "Directory": ""},
				{"ID": "2", "Pattern": "", "Directory": ""},
				{"ID": "3", "Pattern": "", "Directory": ""},
				{"ID": "4", "Pattern": "", "Directory": ""},
				{"ID": "5", "Pattern": "", "Directory": ""}
			]`)
			newFile.Close()
		}
	}
	jsonFile, err := os.Open(filename)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer jsonFile.Close()
	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		log.Fatal(err.Error())
	}
	err = json.Unmarshal(byteValue, &fileServer)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func loadParameters() {
	filename := filepath.Join(basePath(), "data", "parameters.json")
	_, err := os.Stat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			newFile, _ := os.Create(filename)
			newFile.WriteString(`
			[{
            	"ID": "1",
            	"Description": "Description of ID 1",
				"ExecutableFile": "",
				"Host": "",
            	"Port": "",
				"ScriptFile": "",
				"Argument01": "",
	            "Argument02": "",      
	            "Argument03": "",      
	            "Argument04": "",      
	            "Argument05": ""      
            }]
			`)
			newFile.Close()
		}
	}
	jsonFile, err := os.Open(filename)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer jsonFile.Close()
	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		log.Fatal(err.Error())
	}
	err = json.Unmarshal(byteValue, &parameters)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func main() {
	loadFileServer()
	proxyHost = flag.String("host", "127.0.0.1", "Current host")
	proxyPort = flag.String("port", "3030", "Port number")
	flag.Parse()
	go func() {
		mux := http.NewServeMux()
		if theyAreUniqueItems(
			fileServer[0].Pattern,
			fileServer[1].Pattern,
			fileServer[2].Pattern,
			fileServer[3].Pattern,
			fileServer[4].Pattern,
		) {
			for i, _ := range fileServer {
				if isValidPattern(fileServer[i].Pattern) {
					if isValidDir(fileServer[i].Directory) {
						fs := http.FileServer(http.Dir(fileServer[i].Directory))
						mux.Handle(fileServer[i].Pattern, http.StripPrefix(fileServer[i].Pattern, fs))
					}
				}
			}
		}
		mux.HandleFunc("/", proxyHandler)
		address := fmt.Sprintf("%s:%s", *proxyHost, *proxyPort)
		if err := http.ListenAndServe(address, mux); err != nil {
			log.Fatal(err.Error())
		}
	}()
	loadParameters()
	application := app.New()
	window = application.NewWindow("FastCGITester")
	faviconPath := filepath.Join(basePath(), "images", "favicon.png")
	resource, err := fyne.LoadResourceFromPath(faviconPath)
	if err == nil {
		window.SetIcon(resource)
	}

	tableInfo := widget.NewTable(
		func() (int, int) {
			return len(parameters), COLUMNS_TOTAL_PARAMETERS
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("Template")
			label.Wrapping = fyne.TextWrapWord
			return label
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			parameter := parameters[id.Row]
			switch id.Col {
			case 0:
				label.SetText(parameter.ID)
			case 1:
				label.SetText(parameter.Description)
			case 2:
				label.SetText(parameter.ExecutableFile)
			case 3:
				label.SetText(parameter.Host)
			case 4:
				label.SetText(parameter.Port)
			case 5:
				label.SetText(parameter.ScriptFile)
			case 6:
				label.SetText(parameter.Argument01)
			case 7:
				label.SetText(parameter.Argument02)
			case 8:
				label.SetText(parameter.Argument03)
			case 9:
				label.SetText(parameter.Argument04)
			case 10:
				label.SetText(parameter.Argument05)
			}
			label.Alignment = fyne.TextAlignLeading
			label.TextStyle = fyne.TextStyle{Bold: false}
			label.Refresh()
		},
	)
	headers := []string{
		"ID",
		"Description",
		"Executable file",
		"Host",
		"Port",
		"Script file",
		"Argument 01",
		"Argument 02",
		"Argument 03",
		"Argument 04",
		"Argument 05",
	}
	tableInfo.CreateHeader = func() fyne.CanvasObject {
		label := widget.NewLabel("Header")
		label.TextStyle = fyne.TextStyle{Bold: true}
		return label
	}
	tableInfo.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		label := template.(*widget.Label)
		if id.Col >= 0 && id.Col < len(headers) {
			label.SetText(headers[id.Col])
		} else {
			label.SetText(fmt.Sprintf("Col %d", id.Col))
		}
	}
	tableInfo.ShowHeaderRow = true
	for i := range parameters {
		if i > -1 {
			tableInfo.SetRowHeight(i, 80)
		}
	}
	for i := range COLUMNS_TOTAL_PARAMETERS {
		if i == 0 {
			tableInfo.SetColumnWidth(i, 50)
		} else {
			tableInfo.SetColumnWidth(i, 300)
		}
	}
	tableInfo.OnSelected = func(id widget.TableCellID) {
		selectedRow = id.Row
		selectedColumn = id.Col
	}

	buttonBrowser := widget.NewButton("Browser", func() {
		if selectedRow >= 0 && selectedColumn == 0 && len(parameters) > 0 {
			if *proxyPort == parameters[selectedRow].Port {
				dialog.ShowInformation(
					"Attention",
					fmt.Sprintf(
						"Port %s is being used by this application.",
						parameters[selectedRow].Port,
					),
					window,
				)
				return
			}
			if currentCmd != nil && currentCmd.Process != nil {
				err = currentCmd.Process.Kill()
				if err != nil {
					dialog.ShowInformation(
						"Attention",
						fmt.Sprintf(
							"Error: %s You need to terminate process PID %d and/or restart this application.",
							err.Error(),
							currentCmd.Process.Pid,
						),
						window,
					)
					return
				}
			}
			currentCmd = exec.Command(
				parameters[selectedRow].ExecutableFile,
				parameters[selectedRow].Argument01,
				parameters[selectedRow].Argument02,
				parameters[selectedRow].Argument03,
				parameters[selectedRow].Argument04,
				parameters[selectedRow].Argument05,
			)
			currentCmd.Env = append(os.Environ(), "PHP_FCGI_MAX_REQUESTS=0")

			// On Linux, disable this block
			currentCmd.SysProcAttr = &windows.SysProcAttr{
				CreationFlags: windows.CREATE_NO_WINDOW,
				HideWindow:    true,
			}

			err = currentCmd.Start()
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			closeBrowser()
			openBrowser()
		} else {
			dialog.ShowInformation(
				"Information",
				"Select the cell that contains a valid ID.",
				window,
			)
		}
	})

	buttonDelete := widget.NewButton("Delete", func() {
		if selectedRow >= 0 && selectedColumn == 0 && len(parameters) > 0 {
			parameter := parameters[selectedRow]
			dialog.ShowConfirm(
				"Confirm",
				fmt.Sprintf("Delete the row with ID %s ?", parameter.ID),
				func(b bool) {
					if b {
						parameter.Delete()
						saveParameters()
						if selectedRow >= len(parameters) && len(parameters) > 0 {
							selectedRow = len(parameters) - 1
						}
						tableInfo.Refresh()
						if len(parameters) > 0 {
							tableInfo.Select(widget.TableCellID{Row: selectedRow, Col: 0})
						}
					}
				},
				window,
			)
		} else {
			dialog.ShowInformation(
				"Information",
				"Select the cell that contains a valid ID.",
				window,
			)
		}
	})

	buttonEdit := widget.NewButton("Edit", func() {
		if selectedRow >= 0 && selectedColumn == 0 && len(parameters) > 0 {
			parameter := parameters[selectedRow]
			description := widget.NewEntry()
			description.SetText(parameter.Description)
			executableFile := widget.NewEntry()
			executableFile.SetText(parameter.ExecutableFile)
			host := widget.NewEntry()
			host.SetText(parameter.Host)
			port := widget.NewEntry()
			port.SetText(parameter.Port)
			scriptFile := widget.NewEntry()
			scriptFile.SetText(parameter.ScriptFile)
			argument01 := widget.NewEntry()
			argument01.SetText(parameter.Argument01)
			argument02 := widget.NewEntry()
			argument02.SetText(parameter.Argument02)
			argument03 := widget.NewEntry()
			argument03.SetText(parameter.Argument03)
			argument04 := widget.NewEntry()
			argument04.SetText(parameter.Argument04)
			argument05 := widget.NewEntry()
			argument05.SetText(parameter.Argument05)
			executableFileContainer := container.NewBorder(nil, nil, nil, widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(executableFile)
			}), executableFile)
			scriptFileContainer := container.NewBorder(nil, nil, nil, widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(scriptFile)
			}), scriptFile)
			buttons01 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(argument01)
			}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
				dirDialog(argument01)
			}))
			argument01Container := container.NewBorder(nil, nil, nil, buttons01, argument01)
			buttons02 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(argument02)
			}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
				dirDialog(argument02)
			}))
			argument02Container := container.NewBorder(nil, nil, nil, buttons02, argument02)
			buttons03 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(argument03)
			}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
				dirDialog(argument03)
			}))
			argument03Container := container.NewBorder(nil, nil, nil, buttons03, argument03)
			buttons04 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(argument04)
			}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
				dirDialog(argument04)
			}))
			argument04Container := container.NewBorder(nil, nil, nil, buttons04, argument04)
			buttons05 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
				fileDialog(argument05)
			}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
				dirDialog(argument05)
			}))
			argument05Container := container.NewBorder(nil, nil, nil, buttons05, argument05)
			items := []*widget.FormItem{
				widget.NewFormItem("Description:", description),
				widget.NewFormItem("Executable file:", executableFileContainer),
				widget.NewFormItem("Host:", host),
				widget.NewFormItem("Port:", port),
				widget.NewFormItem("Script file:", scriptFileContainer),
				widget.NewFormItem("Argument 01:", argument01Container),
				widget.NewFormItem("Argument 02:", argument02Container),
				widget.NewFormItem("Argument 03:", argument03Container),
				widget.NewFormItem("Argument 04:", argument04Container),
				widget.NewFormItem("Argument 05:", argument05Container),
			}
			d := dialog.NewForm(fmt.Sprintf("Edit parameter %s", parameter.ID), "Ok", "Cancel", items, func(b bool) {
				if b {
					parameter := &Parameter{
						ID:             parameter.ID,
						Description:    strings.Trim(description.Text, " "),
						ExecutableFile: strings.Trim(executableFile.Text, " "),
						Host:           strings.Trim(host.Text, " "),
						Port:           strings.Trim(port.Text, " "),
						ScriptFile:     strings.Trim(scriptFile.Text, " "),
						Argument01:     strings.Trim(argument01.Text, " "),
						Argument02:     strings.Trim(argument02.Text, " "),
						Argument03:     strings.Trim(argument03.Text, " "),
						Argument04:     strings.Trim(argument04.Text, " "),
						Argument05:     strings.Trim(argument05.Text, " "),
					}
					parameter.Update()
					saveParameters()
					tableInfo.Refresh()
					tableInfo.Select(widget.TableCellID{Row: selectedRow, Col: 0})
				}
			},
				window,
			)
			d.Resize(fyne.NewSize(800, 450))
			d.Show()
		} else {
			dialog.ShowInformation(
				"Information",
				"Select the cell that contains a valid ID.",
				window,
			)
		}
	})

	buttonFileServer := widget.NewButton("File Server", func() {
		pattern01 := widget.NewEntry()
		pattern01.SetText(fileServer[0].Pattern)
		pattern02 := widget.NewEntry()
		pattern02.SetText(fileServer[1].Pattern)
		pattern03 := widget.NewEntry()
		pattern03.SetText(fileServer[2].Pattern)
		pattern04 := widget.NewEntry()
		pattern04.SetText(fileServer[3].Pattern)
		pattern05 := widget.NewEntry()
		pattern05.SetText(fileServer[4].Pattern)
		directory01 := widget.NewEntry()
		directory01.SetText(fileServer[0].Directory)
		directory02 := widget.NewEntry()
		directory02.SetText(fileServer[1].Directory)
		directory03 := widget.NewEntry()
		directory03.SetText(fileServer[2].Directory)
		directory04 := widget.NewEntry()
		directory04.SetText(fileServer[3].Directory)
		directory05 := widget.NewEntry()
		directory05.SetText(fileServer[4].Directory)
		container01 := container.NewGridWithRows(
			2,
			pattern01,
			container.NewBorder(
				nil,
				nil,
				nil,
				widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() { dirDialog(directory01) }), directory01),
		)
		container02 := container.NewGridWithRows(
			2,
			pattern02,
			container.NewBorder(
				nil,
				nil,
				nil,
				widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() { dirDialog(directory02) }), directory02),
		)
		container03 := container.NewGridWithRows(
			2,
			pattern03,
			container.NewBorder(
				nil,
				nil,
				nil,
				widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() { dirDialog(directory03) }), directory03),
		)
		container04 := container.NewGridWithRows(
			2,
			pattern04,
			container.NewBorder(
				nil,
				nil,
				nil,
				widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() { dirDialog(directory04) }), directory04),
		)
		container05 := container.NewGridWithRows(
			2,
			pattern05,
			container.NewBorder(
				nil,
				nil,
				nil,
				widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() { dirDialog(directory05) }), directory05),
		)
		items := []*widget.FormItem{
			widget.NewFormItem("Pattern 01:", container01),
			widget.NewFormItem("Pattern 02:", container02),
			widget.NewFormItem("Pattern 03:", container03),
			widget.NewFormItem("Pattern 04:", container04),
			widget.NewFormItem("Pattern 05:", container05),
		}
		d := dialog.NewForm("File Server", "Ok", "Cancel", items, func(b bool) {
			if b {
				if !theyAreUniqueItems(
					pattern01.Text,
					pattern02.Text,
					pattern03.Text,
					pattern04.Text,
					pattern05.Text,
				) {
					dialog.ShowInformation(
						"Attention",
						"There cannot be identical patterns.",
						window,
					)
					return
				}
				fileServer[0].Pattern = strings.Trim(pattern01.Text, " ")
				fileServer[1].Pattern = strings.Trim(pattern02.Text, " ")
				fileServer[2].Pattern = strings.Trim(pattern03.Text, " ")
				fileServer[3].Pattern = strings.Trim(pattern04.Text, " ")
				fileServer[4].Pattern = strings.Trim(pattern05.Text, " ")
				fileServer[0].Directory = strings.Trim(directory01.Text, " ")
				fileServer[1].Directory = strings.Trim(directory02.Text, " ")
				fileServer[2].Directory = strings.Trim(directory03.Text, " ")
				fileServer[3].Directory = strings.Trim(directory04.Text, " ")
				fileServer[4].Directory = strings.Trim(directory05.Text, " ")
				saveFileServer()
				s := "Patterns have been saved, but they will only take effect if:\n"
				s += "1) They begin and end with the / character and contain no spaces.\n"
				s += "2) The directories specified are valid.\n\n"
				s += "This application will need to be restarted for the changes to take effect."
				dialog.ShowInformation("Information", s, window)
			}
		},
			window,
		)
		d.Resize(fyne.NewSize(800, 450))
		d.Show()
	})

	buttonNew := widget.NewButton("New", func() {
		description := widget.NewEntry()
		executableFile := widget.NewEntry()
		scriptFile := widget.NewEntry()
		host := widget.NewEntry()
		port := widget.NewEntry()
		argument01 := widget.NewEntry()
		argument02 := widget.NewEntry()
		argument03 := widget.NewEntry()
		argument04 := widget.NewEntry()
		argument05 := widget.NewEntry()
		executableFileContainer := container.NewBorder(nil, nil, nil, widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(executableFile)
		}), executableFile)
		scriptFileContainer := container.NewBorder(nil, nil, nil, widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(scriptFile)
		}), scriptFile)
		buttons01 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(argument01)
		}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			dirDialog(argument01)
		}))
		argument01Container := container.NewBorder(nil, nil, nil, buttons01, argument01)
		buttons02 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(argument02)
		}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			dirDialog(argument02)
		}))
		argument02Container := container.NewBorder(nil, nil, nil, buttons02, argument02)
		buttons03 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(argument03)
		}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			dirDialog(argument03)
		}))
		argument03Container := container.NewBorder(nil, nil, nil, buttons03, argument03)
		buttons04 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(argument04)
		}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			dirDialog(argument04)
		}))
		argument04Container := container.NewBorder(nil, nil, nil, buttons04, argument04)
		buttons05 := container.NewHBox(widget.NewButtonWithIcon("", theme.FileIcon(), func() {
			fileDialog(argument05)
		}), widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			dirDialog(argument05)
		}))
		argument05Container := container.NewBorder(nil, nil, nil, buttons05, argument05)
		items := []*widget.FormItem{
			widget.NewFormItem("Description:", description),
			widget.NewFormItem("Executable file:", executableFileContainer),
			widget.NewFormItem("Host:", host),
			widget.NewFormItem("Port:", port),
			widget.NewFormItem("Script file:", scriptFileContainer),
			widget.NewFormItem("Argument 01:", argument01Container),
			widget.NewFormItem("Argument 02:", argument02Container),
			widget.NewFormItem("Argument 03:", argument03Container),
			widget.NewFormItem("Argument 04:", argument04Container),
			widget.NewFormItem("Argument 05:", argument05Container),
		}
		d := dialog.NewForm("New parameter", "Ok", "Cancel", items, func(b bool) {
			if b {
				var id int
				if len(parameters) > 0 {
					id, err = strconv.Atoi(parameters[len(parameters)-1].ID)
					if err != nil {
						id = 0
					}
				}
				id++
				parameter := &Parameter{
					ID:             strconv.Itoa(id),
					Description:    strings.Trim(description.Text, " "),
					ExecutableFile: strings.Trim(executableFile.Text, " "),
					Host:           strings.Trim(host.Text, " "),
					Port:           strings.Trim(port.Text, " "),
					ScriptFile:     strings.Trim(scriptFile.Text, " "),
					Argument01:     strings.Trim(argument01.Text, " "),
					Argument02:     strings.Trim(argument02.Text, " "),
					Argument03:     strings.Trim(argument03.Text, " "),
					Argument04:     strings.Trim(argument04.Text, " "),
					Argument05:     strings.Trim(argument05.Text, " "),
				}
				parameter.Create()
				saveParameters()
				row := len(parameters) - 1
				tableInfo.SetRowHeight(row, 80)
				tableInfo.Select(widget.TableCellID{Row: row, Col: 0})
			}
		},
			window,
		)
		d.Resize(fyne.NewSize(800, 450))
		d.Show()
	})

	buttonsLayout := container.NewHBox(
		buttonFileServer,
		layout.NewSpacer(),
		buttonNew,
		buttonEdit,
		buttonDelete,
		buttonBrowser,
	)
	finalLayout := container.NewBorder(nil, buttonsLayout, nil, nil, tableInfo)
	window.SetContent(finalLayout)
	window.Resize(fyne.NewSize(1200, 600))
	window.CenterOnScreen()
	window.SetCloseIntercept(func() {
		if currentCmd != nil && currentCmd.Process != nil {
			currentCmd.Process.Kill()
		}
		window.Close()
	})
	window.SetOnClosed(func() {
		closeBrowser()
	})
	window.ShowAndRun()
}

func openBrowser() {
	var err error
	browser, err = lorca.New(
		fmt.Sprintf("http://%s:%s", *proxyHost, *proxyPort),
		filepath.Join(basePath(), "temporary-folder-for-browser"),
		800,
		1000,
		"--disable-application-cache",
		"--disable-extensions",
		"--disable-infobars",
		"--disable-plugins",
		"--disable-web-security",
		"--disk-cache-size=1",
		"--excludeSwitches:enable-automation",
		"--media-cache-size=1",
		"--no-sandbox",
		"--remote-allow-origins=*",
		"--safebrowsing.enabled=false",
		"--safebrowsing_for_trusted_sources_enabled=false",
		"--window-position=0,0",
	)
	if err != nil {
		if strings.ToLower(err.Error()) == "eof" {
			dialog.ShowInformation(
				"Information",
				fmt.Sprintf(
					"%s",
					"A browser is already open. It must be closed.",
				),
				window,
			)
			return
		}
		dialog.ShowError(err, window)
	}
}

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	address := parameters[selectedRow].Host
	if len(parameters[selectedRow].Port) > 0 {
		address = fmt.Sprintf("%s:%s", address, parameters[selectedRow].Port)
	}
	fcgi, err := fcgiclient.Dial("tcp", address)
	if err != nil {
		s := fmt.Sprintf("%s\n\n%s", err.Error(), "Perhaps pressing F5 or Shift+F5 will solve it.")
		responseText(w, s, http.StatusServiceUnavailable)
		return
	}
	defer fcgi.Close()
	formatHeaderKey := func(key string) string {
		res := make([]byte, len(key))
		for i := 0; i < len(key); i++ {
			c := key[i]
			if c == '-' {
				res[i] = '_'
			} else if c >= 'a' && c <= 'z' {
				res[i] = c - 32
			} else {
				res[i] = c
			}
		}
		return string(res)
	}
	status := r.Header.Get("X-Redirect-Status")
	if status == "" {
		status = "200"
	}
	env := map[string]string{
		"SCRIPT_FILENAME": parameters[selectedRow].ScriptFile,
		"REQUEST_METHOD":  r.Method,
		"REQUEST_URI":     r.URL.RequestURI(),
		"QUERY_STRING":    r.URL.RawQuery,
		"SCRIPT_NAME":     r.URL.Path,
		"SERVER_PROTOCOL": r.Proto,
		"REMOTE_ADDR":     r.RemoteAddr,
		"CONTENT_TYPE":    r.Header.Get("Content-Type"),
		"REDIRECT_STATUS": status,
		"PATH_INFO":       r.URL.String(),
	}
	if r.ContentLength > 0 {
		env["CONTENT_LENGTH"] = strconv.FormatInt(r.ContentLength, 10)
	}
	for key, values := range r.Header {
		if len(values) > 0 {
			cgiKey := "HTTP_" + formatHeaderKey(key)
			env[cgiKey] = values[0]
		}
	}
	response, err := fcgi.Request(env, r.Body)
	if err != nil {
		s := fmt.Sprintf("%s\n\n%s", err.Error(), "Perhaps pressing F5 or Shift+F5 will solve it.")
		responseText(w, s, http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	for key, values := range response.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	io.Copy(w, response.Body)
}

func responseText(w http.ResponseWriter, text string, statusCode int64) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Allow-Methods", "*")
	w.WriteHeader(int(statusCode))
	w.Write([]byte(text))
}

func saveFileServer() {
	filename := filepath.Join(basePath(), "data", "fileserver.json")
	byteValue, err := json.MarshalIndent(fileServer, "", "\t")
	if err != nil {
		log.Fatal(err.Error())
	}
	err = os.MkdirAll(filepath.Dir(filename), 0755)
	if err != nil {
		log.Fatal(err.Error())
	}
	err = os.WriteFile(filename, byteValue, 0644)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func saveParameters() {
	filename := filepath.Join(basePath(), "data", "parameters.json")
	byteValue, err := json.MarshalIndent(parameters, "", "\t")
	if err != nil {
		log.Fatal(err.Error())
	}
	err = os.MkdirAll(filepath.Dir(filename), 0755)
	if err != nil {
		log.Fatal(err.Error())
	}
	err = os.WriteFile(filename, byteValue, 0644)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func theyAreUniqueItems(items ...string) bool {
	seen := make(map[string]struct{}, len(items))
	for _, s := range items {
		trimmed := strings.TrimSpace(s)
		if len(trimmed) == 0 {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, itExists := seen[key]; itExists {
			return false
		}
		seen[key] = struct{}{}
	}
	return true
}
