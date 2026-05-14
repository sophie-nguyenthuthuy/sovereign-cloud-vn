# CAM KẾT MỨC DỊCH VỤ (SLA)

## 1. ĐỊNH NGHĨA

- *Khả dụng* (Availability): tỉ lệ phần trăm thời gian dịch vụ đáp ứng yêu cầu
  trong một tháng dương lịch, không tính thời gian bảo trì đã được thông báo
  trước ≥ 72 giờ.
- *Thời gian gián đoạn không kế hoạch*: tổng số phút dịch vụ không khả dụng.
- *Phí dịch vụ tháng*: tổng giá trị (chưa VAT) của các SKU bị ảnh hưởng trong
  tháng vi phạm.

## 2. MỤC TIÊU

| Dịch vụ                                | Khả dụng tối thiểu | RPO | RTO |
| -------------------------------------- | ------------------ | --- | --- |
| Mặt phẳng điều khiển (control plane)   | 99,95 %            | n/a | 15 phút |
| K8s control plane (HA, đa AZ)          | 99,95 %            | n/a | 15 phút |
| K8s control plane (1 AZ)               | 99,5  %            | n/a | 4 giờ   |
| Bare-metal host                        | 99,9  %            | n/a | 4 giờ   |
| Block storage (SSD NVMe)               | 99,99 %            | 0   | 0       |
| Object storage                         | 99,99 %            | 0   | 0       |
| Hoá đơn điện tử (phát hành GDT)        | 99,5  %            | n/a | 1 giờ   |

## 3. BỒI HOÀN

| Khả dụng thực tế      | Mức bồi hoàn (% phí dịch vụ tháng) |
| --------------------- | ----------------------------------- |
| < 99,95 % và ≥ 99,0 % | 10 %                                |
| < 99,0  % và ≥ 95,0 % | 20 %                                |
| < 95,0  %             | 30 %                                |

Bồi hoàn được khấu trừ vào hoá đơn của tháng kế tiếp.

## 4. QUY TRÌNH YÊU CẦU BỒI HOÀN

Bên B gửi yêu cầu bằng văn bản trong vòng **30 ngày** kể từ ngày kết thúc
tháng vi phạm, kèm bằng chứng (mã ticket, log của Bên A). Bên A xác nhận hoặc
phản hồi trong **15 ngày** làm việc.

## 5. KÊNH HỖ TRỢ

| Mức                  | Kênh                       | Thời gian phản hồi |
| -------------------- | -------------------------- | ------------------ |
| Khẩn cấp (S0)        | Hotline 1800-XXX-XXX (24/7) | 15 phút            |
| Nghiêm trọng (S1)    | Hotline / email            | 1 giờ              |
| Trung bình (S2)      | Portal / email             | 4 giờ làm việc     |
| Thấp (S3)            | Portal                     | 1 ngày làm việc    |
