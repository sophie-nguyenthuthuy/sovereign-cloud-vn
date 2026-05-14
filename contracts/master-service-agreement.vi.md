# HỢP ĐỒNG CUNG CẤP DỊCH VỤ ĐIỆN TOÁN ĐÁM MÂY

**Số hợp đồng:** _____________________  **Ngày ký:** ___ tháng ___ năm 20___

> Đây là *mẫu hợp đồng* được công bố để tham khảo. Bản chính thức được tạo bởi
> hệ thống `services/contracts` cho từng khách hàng và được ký bằng chữ ký số
> theo Luật Giao dịch điện tử 2023.

## CĂN CỨ PHÁP LÝ

- Bộ luật Dân sự số 91/2015/QH13;
- Luật Thương mại số 36/2005/QH11;
- Luật An ninh mạng số 24/2018/QH14 và **Nghị định 53/2022/NĐ-CP**;
- Luật Bảo vệ dữ liệu cá nhân (đang dự thảo) và **Nghị định 13/2023/NĐ-CP**;
- Luật Giao dịch điện tử số 20/2023/QH15;
- Nhu cầu sử dụng dịch vụ của Bên B và khả năng cung cấp của Bên A.

## CÁC BÊN

**BÊN A — BÊN CUNG CẤP**

- Tên: **CÔNG TY SOVEREIGN CLOUD VIỆT NAM**
- Mã số thuế: ___________________________
- Trụ sở: ______________________________
- Đại diện: ____________________________ — Chức vụ: __________
- Tài khoản VNĐ: ______________________

**BÊN B — KHÁCH HÀNG**

- Tên: ________________________________
- Mã số thuế: __________________________
- Trụ sở: ______________________________
- Đại diện: ____________________________ — Chức vụ: __________

## ĐIỀU 1. ĐỐI TƯỢNG HỢP ĐỒNG

Bên A cung cấp cho Bên B dịch vụ điện toán đám mây có chủ quyền, bao gồm:

a) Dịch vụ Kubernetes quản lý (managed K8s) đặt tại trung tâm dữ liệu thuộc
   khu vực `vn-hn-1` (Hà Nội) hoặc `vn-hcm-1` (TP. Hồ Chí Minh);
b) Dịch vụ máy chủ bare-metal (cho thuê chuyên dụng);
c) Lưu trữ, băng thông, giám sát, ghi nhật ký và các dịch vụ phụ trợ.

## ĐIỀU 2. KHU TRÚ DỮ LIỆU (NGHỊ ĐỊNH 53/2022/NĐ-CP)

2.1. Toàn bộ dữ liệu của Bên B và người dùng cuối tại Việt Nam được **lưu trữ
và xử lý trên lãnh thổ Việt Nam**, tại trung tâm dữ liệu đã đăng ký.

2.2. Bên A cam kết **không** sao chép, truyền hoặc xử lý dữ liệu của Bên B ra
ngoài lãnh thổ Việt Nam khi chưa có thoả thuận bằng văn bản.

2.3. Bên A xuất bản hàng ngày **bản chứng thực khu trú dữ liệu** có chữ ký số,
Bên B có quyền truy cập và kiểm chứng.

2.4. Dữ liệu nhật ký hệ thống được lưu trữ tối thiểu **24 (hai mươi bốn) tháng**.

## ĐIỀU 3. PHẠM VI XỬ LÝ DỮ LIỆU CÁ NHÂN

Chi tiết tại **Phụ lục DPA** (data-processing-addendum.vi.md). Bên B là Bên
kiểm soát dữ liệu, Bên A là Bên xử lý dữ liệu theo Nghị định 13/2023/NĐ-CP.

## ĐIỀU 4. GIÁ DỊCH VỤ VÀ THANH TOÁN

4.1. Đồng tiền thanh toán: **Việt Nam đồng (VNĐ)**.

4.2. Đơn giá theo bảng giá công bố tại <https://portal.scvn.example/pricing>.
Đơn giá chưa bao gồm thuế giá trị gia tăng (VAT). VAT mức chuẩn 10% theo quy
định hiện hành.

4.3. Hoá đơn điện tử phát hành theo **Thông tư 78/2021/TT-BTC** và Nghị định
123/2020/NĐ-CP, có mã của cơ quan thuế, gửi tới email Bên B đăng ký.

4.4. Chu kỳ thanh toán: hàng tháng. Hạn thanh toán: 15 ngày kể từ ngày phát
hành hoá đơn. Phạt chậm thanh toán: 0,03 %/ngày, tối đa 8 % giá trị hoá đơn.

## ĐIỀU 5. CAM KẾT MỨC DỊCH VỤ (SLA)

Chi tiết tại **sla.vi.md**. Mức bồi hoàn tối đa 30 % phí dịch vụ tháng vi phạm.

## ĐIỀU 6. BẢO MẬT

Hai Bên cam kết giữ bí mật thông tin trong và sau khi chấm dứt hợp đồng,
trong thời hạn **05 (năm) năm**.

## ĐIỀU 7. YÊU CẦU CỦA CƠ QUAN NHÀ NƯỚC

7.1. Bên A có quyền cung cấp dữ liệu cho cơ quan có thẩm quyền khi có yêu cầu
hợp pháp bằng văn bản theo Luật An ninh mạng Điều 26.

7.2. Trừ trường hợp có lệnh giữ bí mật, Bên A sẽ thông báo cho Bên B trước khi
cung cấp dữ liệu. Quy trình chi tiết tại
<https://github.com/scvn/sovereign-cloud-vn/blob/main/docs/compliance/mps-access.md>.

## ĐIỀU 8. CHẤM DỨT HỢP ĐỒNG

8.1. Hợp đồng có thể chấm dứt bằng văn bản với thời hạn báo trước **30 ngày**.

8.2. Trong thời hạn **90 ngày** kể từ ngày chấm dứt, Bên B có quyền tải về toàn
bộ dữ liệu của mình. Sau thời hạn này, dữ liệu sẽ được Bên A xoá hoàn toàn
(không thể khôi phục) và phát hành chứng thư xoá dữ liệu cho Bên B.

## ĐIỀU 9. GIẢI QUYẾT TRANH CHẤP

Hợp đồng được điều chỉnh bởi pháp luật Việt Nam. Tranh chấp giải quyết tại
**Trung tâm Trọng tài Quốc tế Việt Nam (VIAC)** theo Quy tắc tố tụng trọng tài
VIAC; ngôn ngữ trọng tài: tiếng Việt; địa điểm: Hà Nội.

## ĐIỀU 10. HIỆU LỰC

Hợp đồng có hiệu lực kể từ ngày ký, được lập thành 02 bản tiếng Việt có giá trị
pháp lý như nhau, mỗi Bên giữ 01 bản; hoặc 01 bản điện tử có chữ ký số của hai
Bên theo Luật Giao dịch điện tử 2023.

|              | **BÊN A**                  | **BÊN B**                  |
| ------------ | -------------------------- | -------------------------- |
| Ký tên       | ________________________  | ________________________  |
| Họ và tên    | ________________________  | ________________________  |
| Chức vụ      | ________________________  | ________________________  |
| Ngày ký      | ________________________  | ________________________  |
