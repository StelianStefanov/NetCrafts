package src

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func SaveToJson(dataMap map[int]Device) {
	data, err := json.MarshalIndent(dataMap, "", "  ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = os.WriteFile("nmap_scan.json", data, 0644)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}

func ReadJson() map[int]Device {
	data, err := os.ReadFile("nmap_scan.json")
	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}

	var dataMap map[int]Device
	err = json.Unmarshal(data, &dataMap)
	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}

	return dataMap
}

func FormatNmapResult(devices []string) map[int]Device {
	outputMap := make(map[int]Device)
	idx := 0
	for _, device := range devices {
		deviceSlice := strings.Fields(device)
		if len(deviceSlice) < 3 {
			continue
		}
		outputMap[idx] = Device{
			IP:   deviceSlice[0],
			MAC:  deviceSlice[1],
			Name: strings.Join(deviceSlice[2:], " "),
		}
		idx++
	}

	return outputMap
}
