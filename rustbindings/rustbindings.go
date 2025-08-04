package rustbindings

/*
#cgo LDFLAGS: -L/home/mbougrin/GolandProjects/StairlingTest/rust_core/target/release -lrust_core
#include <stdlib.h>

extern void ingest_data(const char* input);
extern const char* compute_balance(const char* driver_id, const char* period);
extern char* get_rides_json();
*/
import "C"
import (
	"io"
	"os"
	"unsafe"
)

func CallRustIngestCsv(reader io.Reader) error {
	tmpFile, err := os.CreateTemp("", "upload-*.csv")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	io.Copy(tmpFile, reader)
	tmpFile.Seek(0, 0)

	cStr := C.CString(tmpFile.Name())
	defer C.free(unsafe.Pointer(cStr))
	C.ingest_data(cStr)

	return nil
}

func CallRustIngestJson(reader io.Reader) error {
	tmpFile, err := os.CreateTemp("", "upload-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	io.Copy(tmpFile, reader)
	tmpFile.Seek(0, 0)

	cStr := C.CString(tmpFile.Name())
	defer C.free(unsafe.Pointer(cStr))
	C.ingest_data(cStr)

	return nil
}

func CallGetIngest() string {
	return C.GoString(C.get_rides_json())
}

func CallRustBalance(driverID, period string) string {
	cID := C.CString(driverID)
	cPeriod := C.CString(period)
	defer C.free(unsafe.Pointer(cID))
	defer C.free(unsafe.Pointer(cPeriod))

	result := C.compute_balance(cID, cPeriod)
	return C.GoString(result)
}
