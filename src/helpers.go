package src

import (
	"encoding/json"
	"fmt"
	"os"
)

func SaveToJson(dataMap map[int]Device) {
	data, err := json.MarshalIndent(dataMap, "", "  ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Save directly to a file
	err = os.WriteFile("nmap_scan.json", data, 0644)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Saved to devices.json")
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

func AddPhysicalConnectionTypeToJson(connectionTypes []string) {
	devices := ReadJson()
	if devices == nil {
		return
	}

	for i, connectionType := range connectionTypes {
		if device, ok := devices[i]; ok {
			device.ConnectionType = connectionType
			devices[i] = device
		}
	}

}
