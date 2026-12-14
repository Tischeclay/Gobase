package main

import (
	"fmt"
	"os"
	"time"
	_ "time/tzdata" // 内置时区数据库，系统没装时区数据也能运行。
)

// run 接收一个带时区的时间，以及一个或多个目标时区。
func run(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf(
			"用法：go run tzconvert.go 2026-12-14T09:00:00+08:00 Asia/Shanghai America/New_York",
		)
	}

	meeting, err := time.Parse(time.RFC3339, args[0])
	if err != nil {
		return fmt.Errorf("时间格式错误，请输入带时区的时间：%w", err)
	}

	// 先校验所有时区，避免输出到一半才发现时区名称写错。
	zones := make([]*time.Location, 0, len(args)-1)
	for _, name := range args[1:] {
		zone, err := time.LoadLocation(name)
		if err != nil {
			return fmt.Errorf("无法识别时区 %q：%w", name, err)
		}
		zones = append(zones, zone)
	}

	for _, zone := range zones {
		localTime := meeting.In(zone)
		fmt.Printf("%-20s %s\n",
			zone.String(),
			localTime.Format("2006-01-02 15:04:05 -07:00"),
		)
	}

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "错误：", err)
		os.Exit(1)
	}
}
