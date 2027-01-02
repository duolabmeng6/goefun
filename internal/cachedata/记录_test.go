package cachedata

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test到期时间属性 以任意精度加法为参照，检查 int64 两端及任意时刻的饱和结果。
func Test到期时间属性(t *testing.T) {
	values := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, 1780000000, math.MaxInt64 - 1, math.MaxInt64}
	r := rand.New(rand.NewSource(1024))
	for i := 0; i < 128; i++ {
		values = append(values, int64(r.Uint64()))
	}
	for _, now := range values {
		for _, span := range values {
			total := new(big.Int).Add(big.NewInt(now), big.NewInt(span))
			want := total.Int64()
			if !total.IsInt64() {
				want = math.MaxInt64
				if total.Sign() < 0 {
					want = math.MinInt64
				}
			}
			if got := deadline(now, span); got != want {
				t.Fatalf("时刻 %d 有效期 %d，得到 %d，期望 %d", now, span, got, want)
			}
		}
	}
	testcheck.Requiref(t, !NewItem("长效", math.MaxInt64).Expired() && NewItem("已过期", -1).Expired(), "到期检查失败")
}

// 将订单编号和到期时间写入持久化记录。
func ExampleEncode() {
	data, end, err := Encode(int64(9007199254740993), math.MaxInt64)
	fmt.Println(string(data), end, err)
	// Output:
	// {"DataType":"int64","Data":9007199254740993,"EndTime":9223372036854775807} 9223372036854775807 <nil>
}

// Test缓存记录格式 检查内存原值和已有持久化字段的类型、顺序与数字精度。
func Test缓存记录格式(t *testing.T) {
	item := NewItem(nil, math.MaxInt64)
	testcheck.Requiref(t, item.Data == nil && !item.Expired() && item.EndTime == math.MaxInt64, "长期保存空值 %v", item)
	for _, v := range []any{int64(9007199254740993), int64(math.MinInt64), int64(math.MaxInt64), nil, (*int)(nil), []byte("取件"), json.Number("42"), map[string]string{"书名": "Go & 中文"}} {
		got, end, err := Encode(v, math.MaxInt64)
		want, e := json.Marshal(&Record{DataType: fmt.Sprintf("%T", v), Item: Item{Data: v, EndTime: math.MaxInt64}})
		if err != nil || e != nil || end != item.EndTime || string(got) != string(want) {
			t.Fatalf("%T 写入 %q %v %d，期望 %q %v", v, got, err, end, want, e)
		}
	}
}

// 在内存中保留原始类型。
func ExampleNewItem() {
	item := NewItem(int64(9007199254740993), 60)
	fmt.Printf("%T %v\n", item.Data, item.Data)
	// Output:
	// int64 9007199254740993
}

// 负数有效期会生成已过期的记录。
func ExampleItem_Expired() {
	item := NewItem(1, -1)
	fmt.Println(item.Expired())
	// Output:
	// true
}

// 登记当前后端专用的整数读取方式。
func ExampleRegister() {
	type store struct{}
	Register(func(_ store, key string, exact bool) (any, error) { return exact, nil })
	c := store{}
	exact, err := Lookup(c).Get(c, "订单号")
	fmt.Println(exact, err)
	// Output:
	// true <nil>
}

// 未登记的后端沿用自己的 Get。
func ExampleLookup() {
	fmt.Println(Lookup(struct{}{}) == nil)
	// Output:
	// true
}

// 读取旧版 JSON 缓存中的完整订单号。
func ExampleRead() {
	v, err := Read([]byte(`{"DataType":"int64","Data":9007199254740993,"EndTime":9223372036854775807}`), true)
	fmt.Println(v, err)
	// Output:
	// 9007199254740993 <nil>
}

// Test整数记录属性 核对紧凑记录、重复键和原浮点行为。
func Test整数记录属性(t *testing.T) {
	rng := rand.New(rand.NewSource(386))
	for i := range 2500 {
		n := int64(rng.Uint64())
		record := fmt.Sprintf(`{"DataType":"int64","Data":%d,"EndTime":9223372036854775807}`, n)
		if i%2 == 0 {
			record = `{"Data":true,"Data":null,"D\u0061ta":` + strconv.FormatInt(n, 10) + `,"EndTime":9223372036854775807}`
		}
		if v, end, ok := plainInteger([]byte(record)); ok != (i%2 == 1) || ok && (v != n || end != math.MaxInt64) {
			t.Fatalf("整数识别 %q 得到 %d/%d, %v", record, v, end, ok)
		}
		r, e := Read([]byte(record), true)
		if e != nil || convert.E到整数(r) != n {
			t.Fatalf("精确读取 %s 得到 %+v %v", record, r, e)
		}
		r, e = Read([]byte(record), false)
		if e != nil || r != float64(n) {
			t.Fatalf("普通读取 %s 得到 %+v %v", record, r, e)
		}
	}
	for _, raw := range []string{"-0", "0.99999999999999999", "9007199254740993e0", "012", "+5", "1e999", "0}[]"} {
		data := []byte(`{"DataType":"int64","Data":` + raw + `,"EndTime":9223372036854775807}`)
		var ref Record
		want := json.Unmarshal(data, &ref)
		for _, exact := range []bool{false, true} {
			r, err := Read(data, exact)
			if fmt.Sprint(want) != fmt.Sprint(err) || err == nil && fmt.Sprint(ref.Data) != fmt.Sprint(r) {
				t.Fatalf("%s 读取 %+v %v，标准库 %+v %v", raw, r, err, ref, want)
			}
		}
	}
}

// Test登记整数读法 只匹配声明的具体类型，不向嵌入它的类型传递读取规则。
func Test登记整数读法(t *testing.T) {
	type store string
	type wrapper struct{ store }
	Register(func(s store, key string, exact bool) (any, error) {
		return string(s) + key + strconv.FormatBool(exact), nil
	})
	s := store("单号")
	testcheck.Requiref(t, Lookup(wrapper{s}) == nil && Lookup(s) != nil, "后端类型匹配错误")
	testcheck.Result(Lookup(s).Get(s, "0386")).Require(t, "单号0386true", "读取缓存单号")
}
