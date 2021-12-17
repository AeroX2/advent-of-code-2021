package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type Bitstream struct {
	data  []byte
	index int
}

func (bitstream *Bitstream) give(n int) int64 {
	if n > 8 {
		panic("give > 8")
	}
	i := bitstream.index
	bitstream.index += n

	if i/8 != (i+n)/8 {
		a := (i % 8)
		b := 8 - a
		start := bitstream.data[i/8] << a
		end := bitstream.data[(i+n)/8] >> b
		return int64(((start | end) >> (8 - n)) & ((1 << n) - 1))
	} else {
		mask := byte((1 << n) - 1)
		v := bitstream.data[i/8] >> (8 - (i%8 + n))
		return int64(v & mask)
	}
}

type Literal struct {
	value int64
}

type Operator struct {
	packets []Packet
}

type Packet struct {
	version  int64
	type_id  int64
	literal  *Literal
	operator *Operator
}

func parse_bitstream(bs *Bitstream) Packet {
	version := bs.give(3)
	type_id := bs.give(3)
	if type_id == 4 {
		// Literal value

		c := (bs.give(1) == 1)
		value := bs.give(4)
		for c {
			c = (bs.give(1) == 1)
			value = value<<4 | bs.give(4)
		}

		return Packet{
			version,
			type_id,
			&Literal{
				value,
			},
			nil,
		}
	} else {
		// Operator
		packets := make([]Packet, 0)
		length_type := bs.give(1)
		var length int64

		if length_type == 0 {
			length = int64(bs.index) + (bs.give(8)<<7 | bs.give(7))
			for int64(bs.index) < length {
				packets = append(packets, parse_bitstream(bs))
			}
		} else {
			length = bs.give(8)<<3 | bs.give(3)
			for i := int64(0); i < length; i++ {
				packets = append(packets, parse_bitstream(bs))
			}
		}

		return Packet{
			version,
			type_id,
			nil,
			&Operator{
				packets,
			},
		}
	}
}

func version_sum(packet Packet) int64 {
	sum := packet.version
	if packet.operator != nil {
		for _, packet := range packet.operator.packets {
			sum += version_sum(packet)
		}
	}
	return sum
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		data, err := hex.DecodeString(line)
		check(err)

		bs := Bitstream{data, 0}
		packet := parse_bitstream(&bs)

		count := version_sum(packet)
		fmt.Println(count)
	}
}
