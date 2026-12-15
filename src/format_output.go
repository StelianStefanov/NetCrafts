package src

import (
	"fmt"
	"log"
	"runtime"
)

func DisplayData() {
	var dns string
	var dhcp string
	nmap := make(map[int]Device)

	// Gets OS
	switch os := runtime.GOOS; os {
	case "linux":
		dns = GetDNS()
		dhcp = GetDHCP()
		nmap = Nmap()
	case "windows":
		dns = GetDNSWindows()
		dhcp = GetDHCPWindows()
		nmap = NmapWindows()
	default:
		log.Fatalf("Unsupported os: %s", os)
	}

	fmt.Printf("Gateway: %s\n", GetRouterGateway())
	fmt.Printf("Subnet: %s\n", GetSubnetIP())
	fmt.Printf("External IP: %s\n", GetExternalIP())
	fmt.Printf("DNS: %s\n", dns)
	fmt.Printf("DHCP: %s\n", dhcp)
	fmt.Printf("ISP: %s\n", GetISP())
	fmt.Printf("------------NMAP-SCAN------------\n")
	for _, device := range nmap {
		fmt.Printf("IP: %s | MAC: %s | Name: %s\n", device.IP, device.MAC, device.Name)
	}
}
