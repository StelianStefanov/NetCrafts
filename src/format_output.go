package src

import "fmt"

func DisplayData() {
	fmt.Printf("Gateway: %s\n", GetRouterGateway())
	fmt.Printf("Subnet: %s\n", GetSubnetIP())
	fmt.Printf("External IP: %s\n", GetExternalIP())
	fmt.Printf("DNS: %s\n", GetDNS())
	fmt.Printf("DHCP: %s\n", GetDHCP())
	fmt.Printf("ISP: %s\n", GetISP())
	fmt.Printf("------------NMAP-SCAN------------\n")
	nmap := Nmap()
	for _, device := range nmap {
		fmt.Printf("IP: %s | MAC: %s | Name: %s\n", device.IP, device.MAC, device.Name)
	}
}
