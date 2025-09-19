//go:build !(riscv64 && riscv64.rva23u64)

package float16

const HasArchHalfFloatConvert = false

func archF16ToF32(Float16) float32 { panic("not implement") }
func archF32ToF16(float32) Float16 { panic("not implement") }
