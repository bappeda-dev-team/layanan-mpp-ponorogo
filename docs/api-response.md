# Response dan error reusable

Import package Go berikut di handler; tidak perlu membuat envelope manual:

```go
import (
    "mpp-be-consent/pkg/apiresponse"
    "mpp-be-consent/pkg/apperror"
)

// List: jumlah dihitung dari slice, nil slice otomatis menjadi [].
c.JSON(200, apiresponse.GetAll(items, "Jenis Layanan"))
// Detail, create, update, delete:
c.JSON(200, apiresponse.Get(item, "Jenis Layanan"))
c.JSON(201, apiresponse.Created(item, "Jenis Layanan"))
c.JSON(200, apiresponse.Updated(item, "Jenis Layanan"))
c.JSON(200, apiresponse.Deleted("Jenis Layanan"))
// Pesan kustom:
apiresponse.Write(c, 200, "Success get data", item)
// Error:
apiresponse.Fail(c, apperror.NotFound("Jenis Layanan not found"))
// Detail validasi masuk ke data, tidak menambah field top-level.
apiresponse.Fail(c, apperror.Validation(map[string]string{"kuota": "Minimal 0"}))
```

Contoh di atas adalah alternatif; satu handler hanya mengirim satu respons kemudian return. Constructor generic tersedia: New, Success, Get, GetAll, Created, Updated, Deleted, Error. Created/Updated/Deleted mendukung argumen nama resource opsional agar pemanggilan lama tetap kompatibel. Tidak ada perubahan pada project Java referensi.

Semua respons JSON memiliki tepat empat field, termasuk error. HTTP status selalu sesuai statusCode. GetAll menghitung jumlah aktual, bukan angka hardcode, termasuk setelah filter. Format sukses:
```json
{"success":true,"statusCode":200,"message":"Success get 25 Jenis Layanan","data":[]}
```
`data` pada contoh format tersebut diisi 25 objek pada response nyata. List kosong memakai message "Success get 0 Jenis Layanan" dan data:[]. Contoh error tanpa detail:
```json
{"success":false,"statusCode":404,"message":"Jenis Layanan not found","data":null}
```
Contoh validasi:
```json
{"success":false,"statusCode":400,"message":"Validation failed","data":{"kuota":"Minimal 0"}}
```

Tidak ada timestamp, errors, meta, atau requestId di top-level. Request ID tetap di header X-Request-ID. Untuk list IPP/layanan yang masih mendukung pagination opsional, metadata di header X-Pagination-Page, X-Pagination-Limit dan X-Pagination-Total agar data tetap array. GET all jenis tidak memakai pagination. Semua header tersebut di-expose lewat CORS. Gambar barcode sukses tetap image/png.

Error terkontrol: apperror.BadRequest (400), Validation (400), Unauthorized (401), Forbidden (403), NotFound (404), Conflict (409), RateLimit (429). Semua error tak dikenal dan panic menjadi 500 dengan pesan aman; detail SQL/runtime tidak dibocorkan. Wrapped error didukung melalui errors.As. Jika pemanggil lama memakai apperror.Error.Errors, daftar masuk data.errors, dan detail lainnya di data.details.

Middleware global sudah dipasang di main: apiresponse.ErrorHandler() menangani c.Error(err); apiresponse.Recovery() menangani panic. Handler dapat memilih apiresponse.Fail(c, err) lalu return. Import ulang collection Postman untuk tes format terbaru.

Revisi terbaru: urutan envelope selalu statusCode, success, message, data. Response.MarshalJSON mengubah seluruh key data menjadi camelCase secara rekursif, termasuk map/RawMessage standar pelayanan, jadwal, serta field validasi. Angka tetap presisi (json.Number), string nilai tidak diubah. Payload sumber, request DTO, migration dan JSON di database tetap memakai bentuk sebelumnya. Contoh kode_ipp→kodeIpp, jenis_layanan→jenisLayanan, jam_buka→jamBuka, standar_pelayanan→standarPelayanan. Body POST/PUT tetap snake_case. Jangan memasukkan key camelCase dan snake_case yang akan menjadi nama sama dalam satu objek payload.
