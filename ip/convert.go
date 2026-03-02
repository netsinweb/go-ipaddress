package ip

import (
	"fmt"
	"strconv"
	"strings"
)

func Ip2bit(ip string) string {
	octs := strings.Split(ip, ".")
	bitip := ""
	for _, oct := range octs {
		num, _ := strconv.Atoi(oct)
		bit := fmt.Sprintf("%08b", num)
		bitip += bit
	}
	return bitip
}

func Bit2ip(bit string) string {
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

func GetAddrs(net string) (string, string) {
	ips := strings.Split(net, "/")
	masknum, _ := strconv.Atoi(ips[1])
	bit := Ip2bit(ips[0])
	bitarr := strings.Split(bit, "")
	mskbit := bitarr[0:masknum]

	netbit := strings.Repeat("0", 32-masknum)
	netaddrbit := strings.Join(mskbit, "") + netbit

	brdbit := strings.Repeat("1", 32-masknum)
	broaddrbit := strings.Join(mskbit, "") + brdbit

	return Bit2ip(netaddrbit), Bit2ip(broaddrbit)
}
