package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	ip := "192.168.0.0"
	bitip := ip2bit(ip)
	parsed, _ := strconv.ParseInt(bitip, 2, 64)
	fmt.Println("Ip to bit and number")
	fmt.Println("ip ", ip)
	fmt.Println("bit", bitip)
	fmt.Println("Num", parsed)

	fmt.Println("")

	bit := "11000000101010000000000011010101"
	numip := bit2ip(bit)
	fmt.Println("Bit to ip")
	fmt.Println("bit", bit)
	fmt.Println("ip", numip)

	fmt.Println("")

	net := "192.168.1.33/27"

	netaddr, broaddr := getAddrs(net)
	fmt.Println("Ip and mask to network address and broadcast address")
	fmt.Println("Net", net)
	fmt.Println("NetAddr", netaddr)
	fmt.Println("BroAddr", broaddr)

	fmt.Println("")

	targetip := "192.168.2.1"
	targetnet := "192.168.2.0/30"

	fmt.Println("Is the target IP included in the network?")
	fmt.Println("Target IP", targetip)
	fmt.Println("Target Network", targetnet)

	targetipnum, _ := strconv.ParseInt(ip2bit(targetip), 2, 64)
	targetnetaddr, targetbroaddr := getAddrs(targetnet)
	targetnetaddrnum, _ := strconv.ParseInt(ip2bit(targetnetaddr), 2, 64)
	targetbroaddrnum, _ := strconv.ParseInt(ip2bit(targetbroaddr), 2, 64)
	if targetnetaddrnum <= targetipnum && targetipnum <= targetbroaddrnum {
		fmt.Println("Included in the network")
	} else {
		fmt.Println("Not included...")
	}
}

func ip2bit(ip string) string {
	octs := strings.Split(ip, ".")
	bitip := ""
	for _, oct := range octs {
		num, _ := strconv.Atoi(oct)
		bit := fmt.Sprintf("%08b", num)
		bitip += bit
	}
	return bitip
}

func bit2ip(bit string) string {
	bitarr := strings.Split(bit, "")
	sep := "."
	var builder strings.Builder
	for i := 0; i < 4; i++ {
		if i > 0 {
			builder.WriteString(sep)
		}
		bit := strings.Join(bitarr[i*8:i*8+8], "")
		num, _ := strconv.ParseInt(bit, 2, 64)
		builder.WriteString(strconv.FormatInt(num, 10))
	}
	return builder.String()
}

func getAddrs(net string) (string, string) {
	ips := strings.Split(net, "/")
	masknum, _ := strconv.Atoi(ips[1])
	bit := ip2bit(ips[0])
	bitarr := strings.Split(bit, "")
	mskbit := bitarr[0:masknum]

	netbit := strings.Repeat("0", 32-masknum)
	netaddrbit := strings.Join(mskbit, "") + netbit

	brdbit := strings.Repeat("1", 32-masknum)
	broaddrbit := strings.Join(mskbit, "") + brdbit

	return bit2ip(netaddrbit), bit2ip(broaddrbit)
}
