package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/apache/arrow/go/v14/arrow/array"
	"github.com/apache/arrow/go/v14/arrow/csv"
	"github.com/apache/arrow/go/v14/arrow/memory"
	"github.com/apache/arrow/go/v14/parquet/file"
	"github.com/apache/arrow/go/v14/parquet/pqarrow"
)

func main() {
	// 打开 parquet 文件
	f, err := os.Open("part-00000.parquet")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// 创建 parquet file reader
	parquetReader, err := file.NewParquetReader(f)
	if err != nil {
		log.Fatal(err)
	}
	defer parquetReader.Close()

	// 创建 arrow file reader
	reader, err := pqarrow.NewFileReader(parquetReader, pqarrow.ArrowReadProperties{}, memory.DefaultAllocator)
	if err != nil {
		log.Fatal(err)
	}

	// 读取表数据
	tbl, err := reader.ReadTable(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer tbl.Release()

	// 打印信息
	fmt.Printf("行数: %d\n", tbl.NumRows())
	fmt.Printf("列数: %d\n", tbl.NumCols())

	// 打印列名
	fmt.Println("\n列名:")
	for i := 0; i < int(tbl.NumCols()); i++ {
		fmt.Printf("  - %s\n", tbl.Column(i).Field().Name)
	}

	// 打印前几行数据
	fmt.Println("\n前5行数据:")
	for i := 0; i < int(tbl.NumCols()) && i < 5; i++ {
		col := tbl.Column(i)
		field := col.Field()
		fmt.Printf("\n列: %s\n", field.Name)

		// 获取第一个chunk来打印数据
		chunk := col.Data().Chunk(0)
		for row := 0; row < 5 && row < int(tbl.NumRows()); row++ {
			switch arr := chunk.(type) {
			case *array.String:
				fmt.Printf("  行%d: %s\n", row, arr.Value(row))
			case *array.Int64:
				fmt.Printf("  行%d: %d\n", row, arr.Value(row))
			case *array.Float64:
				fmt.Printf("  行%d: %f\n", row, arr.Value(row))
			case *array.Int32:
				fmt.Printf("  行%d: %d\n", row, arr.Value(row))
			case *array.Float32:
				fmt.Printf("  行%d: %f\n", row, arr.Value(row))
			case *array.Boolean:
				fmt.Printf("  行%d: %t\n", row, arr.Value(row))
			default:
				fmt.Printf("  行%d: %v\n", row, arr)
			}
		}
	}

	// 导出为 CSV
	csvFile, err := os.Create("part-00000.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer csvFile.Close()

	writer := csv.NewWriter(csvFile, tbl.Schema(), csv.WithHeader(true))

	// 使用RecordReader来写入CSV
	rr := array.NewTableReader(tbl, tbl.NumRows())
	defer rr.Release()

	for rr.Next() {
		rec := rr.Record()
		err = writer.Write(rec)
		if err != nil {
			log.Fatal(err)
		}
	}
	writer.Flush()

	fmt.Printf("\n✅ 已导出到 part-00000.csv\n")
}
