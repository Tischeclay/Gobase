package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

const dataFile = "books.json"

// readInput 显示提示并读取一行输入。
// 用户输入结束时返回 false。
func readInput(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)

	if !scanner.Scan() {
		return "", false
	}

	return strings.TrimSpace(scanner.Text()), true
}

// saveAfterChange 在书库发生变化后保存数据。
func saveAfterChange(library *Library) error {
	if err := saveBooks(dataFile, library.List()); err != nil {
		return fmt.Errorf("操作已在内存中完成，但保存失败：%w", err)
	}

	fmt.Println("已保存到", dataFile)
	return nil
}

func run() error {
	books, err := loadBooks(dataFile)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// 文件存在但无法读取或 JSON 格式损坏时，报告错误。
			// 不把它当成空书库，避免覆盖原文件。
			return err
		}

		// 第一次运行时，使用初始图书数据。
		books = []Book{
			{ID: "B001", Title: "Go语言入门"},
			{ID: "B002", Title: "计算机网络", Borrowed: true},
			{ID: "B003", Title: "操作系统"},
		}

		// 保存初始数据，以便下次启动时读取。
		if err := saveBooks(dataFile, books); err != nil {
			return err
		}

		fmt.Println("已创建初始图书数据：", dataFile)
	}

	library := NewLibrary(books)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n===== 图书借阅系统 =====")
		fmt.Println("1. 查看全部图书")
		fmt.Println("2. 查看可借图书")
		fmt.Println("3. 查找图书")
		fmt.Println("4. 添加图书")
		fmt.Println("5. 借出图书")
		fmt.Println("6. 归还图书")
		fmt.Println("7. 删除图书")
		fmt.Println("0. 退出")

		choice, ok := readInput(scanner, "请选择：")
		if !ok {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("读取终端输入：%w", err)
			}
			fmt.Println("\n输入结束，程序退出。")
			return nil
		}

		switch choice {
		case "1":
			printBooks(library.List())

		case "2":
			printBooks(library.Available())

		case "3":
			id, ok := readInput(scanner, "请输入图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			book, found := library.Find(id)
			if !found {
				fmt.Println("没有找到这本书")
				continue
			}

			printBooks([]Book{book})

		case "4":
			id, ok := readInput(scanner, "请输入图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			title, ok := readInput(scanner, "请输入书名：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Add(Book{ID: id, Title: title}); err != nil {
				fmt.Println("添加失败：", err)
				continue
			}

			fmt.Println("添加成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "5":
			id, ok := readInput(scanner, "请输入要借出的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Borrow(id); err != nil {
				fmt.Println("借出失败：", err)
				continue
			}

			fmt.Println("借出成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "6":
			id, ok := readInput(scanner, "请输入要归还的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Return(id); err != nil {
				fmt.Println("归还失败：", err)
				continue
			}

			fmt.Println("归还成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "7":
			id, ok := readInput(scanner, "请输入要删除的图书编号：")
			if !ok {
				fmt.Println("\n输入结束，程序退出。")
				return nil
			}

			if err := library.Delete(id); err != nil {
				fmt.Println("删除失败：", err)
				continue
			}

			fmt.Println("删除成功")
			if err := saveAfterChange(library); err != nil {
				return err
			}

		case "0":
			fmt.Println("再见！")
			return nil

		default:
			fmt.Println("无效选项，请输入 0～7。")
		}
	}
}

func main() {
	library := NewLibrary([]Book{
		{ID: "B001", Title: "Go语言入门"},
		{ID: "B002", Title: "计算机网络", Borrowed: true},
	})

	if err := runHTTP(library); err != nil {
		fmt.Fprintln(os.Stderr, "HTTP error:", err)
		os.Exit(1)
	}
}
