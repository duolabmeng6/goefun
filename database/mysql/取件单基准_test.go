package mysql

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Benchmark筛选取件单 用两条路径构造同一分页查询，检查占位、参数和顺序。
func Benchmark筛选取件单(b *testing.B) {
	for _, n := range []int{1, 8, 64} {
		param := H{"id": 386, "qty": 2}
		named := "SELECT id, name FROM orders WHERE qty >= :qty" + strings.Repeat(" OR id = :id", n) + " ORDER BY id DESC LIMIT 20,10"
		want := strings.NewReplacer(":qty", "?", ":id", "?").Replace(named)
		args := []any{2}
		for range n {
			args = append(args, 386)
		}
		for _, build := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/构建%t", n, build), func(b *testing.B) {
				var q string
				var got []any
				var err error
				for b.Loop() {
					if build {
						stmt := NewMySQLQueryBuilder().Select("id", "name").From("orders").Where("qty", ">=", 2)
						for range n {
							stmt.OrWhere("id", "=", 386)
						}
						q, got = stmt.OrderBy("id", "DESC").Paginate(10, 3).ToSQL()
					} else {
						q, got, err = bindNamed(named, param)
					}
				}
				if err != nil || q != want || !reflect.DeepEqual(got, args) {
					b.Fatalf("%q %v %v", q, got, err)
				}
			})
		}
	}
}
