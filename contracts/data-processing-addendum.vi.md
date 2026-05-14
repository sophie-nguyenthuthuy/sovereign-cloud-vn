# PHỤ LỤC XỬ LÝ DỮ LIỆU CÁ NHÂN (DPA)

Áp dụng cho Hợp đồng dịch vụ điện toán đám mây giữa Bên A (Sovereign Cloud
Việt Nam — *Bên xử lý*) và Bên B (Khách hàng — *Bên kiểm soát*).

Căn cứ pháp lý: **Nghị định 13/2023/NĐ-CP** và Luật An ninh mạng 2018.

## 1. ĐỊNH NGHĨA

- *Dữ liệu cá nhân* (DLCN): thông tin được quy định tại Điều 2 Nghị định
  13/2023/NĐ-CP, bao gồm DLCN cơ bản và DLCN nhạy cảm.
- *Chủ thể dữ liệu*: cá nhân được DLCN phản ánh.
- *Bên kiểm soát / Bên xử lý*: xác định theo Điều 2 Nghị định 13/2023.

## 2. PHẠM VI XỬ LÝ

| Trường              | Nội dung                                                        |
| ------------------- | --------------------------------------------------------------- |
| Mục đích            | Cung cấp dịch vụ điện toán đám mây và hỗ trợ kỹ thuật cho Bên B |
| Loại DLCN           | Tuỳ Bên B đưa lên hệ thống; Bên A *không* chủ động thu thập     |
| Chủ thể dữ liệu     | Người dùng cuối của Bên B                                       |
| Thời hạn xử lý      | Trong thời hạn hợp đồng + 90 ngày để Bên B di chuyển dữ liệu    |
| Lưu trữ tối thiểu   | 24 tháng đối với log hệ thống (Decree 53 Art. 26)               |
| Khu vực xử lý       | Lãnh thổ Việt Nam (vn-hn-1 hoặc vn-hcm-1)                       |

## 3. NGHĨA VỤ CỦA BÊN XỬ LÝ

3.1. Chỉ xử lý DLCN theo chỉ dẫn hợp pháp bằng văn bản của Bên kiểm soát.

3.2. Áp dụng biện pháp an ninh tối thiểu: mã hoá đường truyền (TLS 1.3), mã
hoá lưu trữ (AES-256-GCM), kiểm soát truy cập theo vai trò (RBAC), nhật ký
chống can thiệp (audit log có chữ ký số).

3.3. Hỗ trợ Bên kiểm soát thực hiện các quyền của chủ thể dữ liệu (truy cập,
chỉnh sửa, xoá, hạn chế xử lý, rút lại sự đồng ý).

3.4. Thông báo cho Bên kiểm soát **trong 24 giờ** khi phát hiện sự cố. Hỗ trợ
Bên kiểm soát thực hiện nghĩa vụ thông báo theo Điều 23 Nghị định 13/2023
(thời hạn 72 giờ cho cơ quan có thẩm quyền).

3.5. Không sử dụng bên xử lý phụ khi chưa có sự chấp thuận của Bên kiểm soát.
Danh sách bên xử lý phụ hiện hành: <https://scvn.example/subprocessors>.

3.6. Khi chấm dứt hợp đồng: theo Điều 8 MSA.

## 4. CHUYỂN DỮ LIỆU XUYÊN BIÊN GIỚI

Không áp dụng. Bên xử lý cam kết **không** chuyển DLCN ra ngoài lãnh thổ Việt
Nam trong suốt thời hạn hợp đồng (Decree 53/2022 Art. 26).

## 5. KIỂM TOÁN

Bên kiểm soát có quyền kiểm toán định kỳ tối đa 01 lần/năm, báo trước 30 ngày
bằng văn bản. Bên xử lý cung cấp báo cáo ISO/IEC 27001 và SOC 2 Type II.

## 6. TRÁCH NHIỆM

Trách nhiệm tối đa của Bên xử lý đối với vi phạm phụ lục này là **12 tháng
phí dịch vụ** của 12 tháng liền kề trước thời điểm phát sinh, trừ trường hợp
cố ý hoặc vô ý nghiêm trọng.

## 7. HIỆU LỰC

Phụ lục này có hiệu lực đồng thời với MSA và chấm dứt theo MSA.
