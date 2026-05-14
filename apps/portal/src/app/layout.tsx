import "./globals.css";
import type { Metadata } from "next";
import type { ReactNode } from "react";

export const metadata: Metadata = {
  title: "Sovereign Cloud VN",
  description:
    "Hạ tầng điện toán đám mây có chủ quyền tại Việt Nam — tuân thủ Nghị định 53/2022/NĐ-CP.",
  robots: { index: true, follow: true },
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="vi">
      <body>{children}</body>
    </html>
  );
}
