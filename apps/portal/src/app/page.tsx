import Link from "next/link";
import { formatVND } from "@/lib/vnd";

const PRICES = [
  { sku: "k8s.control-plane.standard", nameVi: "Mặt phẳng điều khiển K8s", unit: "giờ/cluster", priceVnd: 8500 },
  { sku: "k8s.worker.4vcpu-16gb", nameVi: "Worker 4 vCPU · 16 GB", unit: "giờ/node", priceVnd: 9200 },
  { sku: "baremetal.amd.epyc-7763-256g", nameVi: "Bare-metal EPYC 7763 · 256 GB", unit: "giờ/máy", priceVnd: 78000 },
  { sku: "storage.block.ssd-nvme", nameVi: "Block storage SSD NVMe", unit: "GB·tháng", priceVnd: 4800 },
];

export default function Home() {
  return (
    <main className="mx-auto max-w-5xl px-6 py-16">
      <header className="mb-12">
        <p className="text-sm font-medium uppercase tracking-widest text-flag-red">
          Tuân thủ Nghị định 53/2022/NĐ-CP
        </p>
        <h1 className="mt-2 text-4xl font-semibold">Sovereign Cloud Việt Nam</h1>
        <p className="mt-4 max-w-2xl text-lg text-slate-700">
          Managed Kubernetes và máy chủ bare-metal đặt tại Hà Nội và TP. HCM. Hợp đồng tiếng Việt,
          thanh toán bằng VNĐ, hoá đơn điện tử kết nối <abbr title="Tổng cục Thuế">GDT</abbr>.
        </p>
      </header>

      <section className="grid gap-6 md:grid-cols-3">
        <Card title="Khu trú dữ liệu" desc="Toàn bộ dữ liệu lưu trữ và xử lý tại VN. Cam kết kiểm chứng được qua chứng thực hàng ngày." />
        <Card title="VNĐ & VAT 10%" desc="Báo giá, hoá đơn, sổ sách bằng đồng. Tích hợp hoá đơn điện tử (Thông tư 78/2021)." />
        <Card title="Hợp đồng tiếng Việt" desc="MSA, DPA, SLA theo luật Việt Nam. Hỗ trợ chữ ký số (eSign)." />
      </section>

      <section className="mt-16">
        <h2 className="text-2xl font-semibold">Bảng giá công khai</h2>
        <p className="mt-2 text-sm text-slate-600">Giá chưa bao gồm VAT. VAT chuẩn 10%.</p>
        <table className="mt-6 w-full border-collapse text-left">
          <thead className="border-b text-sm uppercase tracking-wide text-slate-500">
            <tr>
              <th className="py-2">SKU</th>
              <th className="py-2">Tên dịch vụ</th>
              <th className="py-2">Đơn vị</th>
              <th className="py-2 text-right">Đơn giá</th>
            </tr>
          </thead>
          <tbody>
            {PRICES.map((p) => (
              <tr key={p.sku} className="border-b">
                <td className="py-3 font-mono text-xs">{p.sku}</td>
                <td className="py-3">{p.nameVi}</td>
                <td className="py-3 text-slate-600">{p.unit}</td>
                <td className="py-3 text-right tabular-nums">{formatVND(p.priceVnd)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <footer className="mt-16 border-t pt-6 text-sm text-slate-500">
        <p>
          © {new Date().getFullYear()} Sovereign Cloud VN. Xem{" "}
          <Link href="/compliance" className="underline">
            chính sách tuân thủ
          </Link>{" "}
          và{" "}
          <Link href="/contracts" className="underline">
            hợp đồng mẫu
          </Link>
          .
        </p>
      </footer>
    </main>
  );
}

function Card({ title, desc }: { title: string; desc: string }) {
  return (
    <div className="rounded-2xl border border-slate-200 p-6">
      <h3 className="font-semibold">{title}</h3>
      <p className="mt-2 text-sm text-slate-600">{desc}</p>
    </div>
  );
}
