//go:build riscv64.rva23u64

package float16

const HasArchHalfFloatConvert = true

func archF16ToF32(f Float16) float32
func archF32ToF16(f float32) Float16
