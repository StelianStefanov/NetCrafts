package src

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os/exec"
	"strings"

	"github.com/jackpal/gateway"
)

type Device struct {
	IP             string `json:"ip"`
	MAC            string `json:"mac"`
	Name           string `json:"name"`
	ConnectionType string `json:"connection_type"`
}

func GetSubnetIP() string {
	addrs, err := net.InterfaceAddrs()

	if err != nil {
		log.Fatal(err)
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)

		if ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
			return ipNet.String()
		}
	}

	return ""
}

func Nmap() {
	subnet := GetSubnetIP()
	if subnet == "" {
		log.Fatal("No Subnet found")
	}

	awk := `/Nmap scan report for/{host=$5; ip=$6; gsub(/[()]/,"",ip); if(!ip){ip=host; host="N/A"}} /MAC Address:/{vendor=substr($0,index($0,"(")); gsub(/[()]/,"",vendor); if(host=="N/A") host=vendor; print ip, $3, host}`
	cmd := fmt.Sprintf("sudo nmap -sn %s | awk '%s'", subnet, awk)
	output, err := exec.Command("bash", "-o", "pipefail", "-c", cmd).CombinedOutput()

	if err != nil {
		log.Fatalf("Nmap scan failed: %v\n%s", err, string(output))
	}

	trimmed := strings.TrimSpace(string(output))
	if trimmed == "" {
		return
	}
	devices := strings.Split(trimmed, "\n")

	outputMap := make(map[int]Device)
	for i, device := range devices {
		deviceSlice := strings.Fields(device)
		outputMap[i] = Device{IP: deviceSlice[0], MAC: deviceSlice[1], Name: deviceSlice[2]}
	}

	SaveToJson(outputMap)
}

// func GetAllIPsInNetwork() []string {
// 	cmd := fmt.Sprintf("nmap -sn -oG - %s | awk '/Up$/{print $2}'", GetSubnetIP())
// 	output, err := exec.Command("sh", "-c", cmd).Output()
// 	if err != nil {
// 		fmt.Println("Error:", err)
// 	}
// 	return strings.Fields(string(output))
// }

func GetRouterGateway() string {
	ip, err := gateway.DiscoverGateway()

	if err != nil {
		fmt.Println("Unable to find router gateway: ", err)
		return ""
	}

	return ip.String()
}

func GetExternalIP() string {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		fmt.Println("Unable to find external IP: ", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Unable to read from body: ", err)
		return ""
	}
	return strings.TrimSpace(string(body))
}

func GetDNS() string {
	cmd := exec.Command("sh", "-c", `nmcli -g IP4.DNS dev show`)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Unable to find DNS: %v\n%s\n", err, strings.TrimSpace(string(output)))
		return ""
	}

	return strings.TrimSpace(string(output))
}

func GetDHCP() string {
	cmd := exec.Command("sh", "-c", `nmcli -g DHCP4.OPTION dev show | awk -F'= ' '/dhcp_server_identifier/ {print $2}'`)
	output, err := cmd.CombinedOutput()
	if strings.TrimSpace(string(output)) == "" {
		log.Fatal("No DHCP found. Most likely using a static IP allocation")
	}

	if err != nil {
		fmt.Printf("Unable to get DNS: %v\n%s\n", err, strings.TrimSpace(string(output)))
	}

	return strings.TrimSpace(string(output))
}

func GetISP() string {
	resp, err := http.Get("https://ipinfo.io/org")
	if err != nil {
		log.Fatal("Unable to connect to ipinfo.io: ", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Unable to read from body: ", err)
	}
	return strings.TrimSpace(string(body))
}
