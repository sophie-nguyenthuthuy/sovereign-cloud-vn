import type { Config } from "tailwindcss";

export default {
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        flag: { red: "#DA251D", yellow: "#FFFF00" },
      },
      fontFamily: {
        sans: ["Inter", "Be Vietnam Pro", "system-ui", "sans-serif"],
      },
    },
  },
  plugins: [],
} satisfies Config;
