# Sovereign Cloud VN

Hạ tầng điện toán đám mây có chủ quyền tại Việt Nam, tuân thủ
**Nghị định 53/2022/NĐ-CP**.

> Doanh nghiệp nước ngoài cung cấp dịch vụ tại Việt Nam và doanh nghiệp Việt Nam
> có người dùng cuối tại Việt Nam phải lưu trữ và xử lý dữ liệu cá nhân, dữ liệu
> hệ thống và dữ liệu quan hệ trên lãnh thổ nước Cộng hòa Xã hội Chủ nghĩa Việt Nam.
> Nền tảng này cung cấp dịch vụ Kubernetes quản lý (managed K8s) và máy chủ
> bare-metal đặt tại Hà Nội và TP. Hồ Chí Minh, thanh toán bằng VNĐ, hợp đồng
> tiếng Việt và cam kết khu trú dữ liệu có thể kiểm chứng.

🇬🇧 [English](README.md)

## Vì sao có dự án này

Nghị định 53/2022/NĐ-CP (hiệu lực 01/10/2022) — văn bản hướng dẫn Luật An ninh
mạng — yêu cầu:

1. **Lưu trữ dữ liệu trong nước** đối với dữ liệu cá nhân, dữ liệu do hệ thống
   tạo ra và dữ liệu quan hệ của người dùng tại Việt Nam.
2. **Thành lập chi nhánh hoặc văn phòng đại diện** đối với doanh nghiệp nước ngoài
   thuộc phạm vi điều chỉnh.
3. **Thời hạn lưu trữ ≥ 24 tháng** đối với dữ liệu thuộc phạm vi; ≥ 24 tháng
   đối với dữ liệu nhật ký.
4. **Quyền truy cập của Bộ Công an** trong thời hạn quy định khi có yêu cầu hợp pháp.

## Khu vực phục vụ

| Khu vực   | Trung tâm dữ liệu | Số AZ | Trạng thái        |
| --------- | ----------------- | ----- | ----------------- |
| `vn-hn-1` | Hà Nội (Cầu Giấy) | 2     | Sẵn sàng (GA)     |
| `vn-hcm-1`| TP. HCM (Thủ Đức) | 2     | Sẵn sàng (GA)     |
| `vn-dn-1` | Đà Nẵng           | 1     | Quy hoạch 2026-Q3 |

## Liên hệ thương mại

Hợp đồng dịch vụ chính: [contracts/master-service-agreement.vi.md](contracts/master-service-agreement.vi.md)
Phụ lục xử lý dữ liệu: [contracts/data-processing-addendum.vi.md](contracts/data-processing-addendum.vi.md)
Cam kết mức dịch vụ (SLA): [contracts/sla.vi.md](contracts/sla.vi.md)

## Giấy phép

Mã nguồn: Apache-2.0. Mẫu hợp đồng: CC-BY-4.0.
