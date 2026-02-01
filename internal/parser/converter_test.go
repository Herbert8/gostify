package parser

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestName(t *testing.T) {
	singBoxCfgFile := "/Volumes/Doc/MyCode/MyProg/Golang/gostify/examples/singbox.json"

	var singBoxCfg *SingBoxConfig
	var err error
	if singBoxCfg, err = LoadSingBoxConfig(singBoxCfgFile); err != nil {
		t.Fatal(err)
	}

	var gostCfg *GOSTConfig
	if gostCfg, err = ConvertSingBoxToGOST(singBoxCfg, "sss", 12345); err != nil {
		t.Fatal(err)
	}

	var gostCfgData []byte
	if gostCfgData, err = yaml.Marshal(gostCfg); err != nil {
		t.Fatal(err)
	}
	t.Log(string(gostCfgData))
	os.WriteFile("/Volumes/Doc/MyCode/MyProg/Golang/gostify/gost.yaml", gostCfgData, 0644)

}
