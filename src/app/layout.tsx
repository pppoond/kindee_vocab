import type { Metadata, Viewport } from "next";
import { Geist, Geist_Mono, IBM_Plex_Sans_Thai_Looped } from "next/font/google";
import "./globals.css";
import { ThemeProvider } from "@/components/theme-provider";
import { AlertProvider } from "@/components/alert-provider";
import NextTopLoader from "nextjs-toploader";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

const ibmPlexThaiLooped = IBM_Plex_Sans_Thai_Looped({
  weight: ["300", "400", "500", "600", "700"],
  subsets: ["thai", "latin"],
  variable: "--font-ibm-plex-thai-looped",
});

const APP_URL =
  process.env.NEXT_PUBLIC_APP_URL || "https://kindee-vocab.vercel.app";

export const metadata: Metadata = {
  metadataBase: new URL(APP_URL),
  title: {
    default: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG ระดับ CEFR A1–C1",
    template: "%s | Kindee Vocab",
  },
  description:
    "เว็บและแอป PWA ฝึกคำศัพท์ภาษาอังกฤษฟรี! เรียนคำศัพท์ Oxford 3000, TOEIC, ท่องเที่ยว-โรงแรม, ธุรกิจ และกริยา 3 ช่อง ผ่านเกม RPG, เติมคำในประโยค, ฝึกฟัง และระบบทบทวน SRS",
  keywords: [
    "คำศัพท์ภาษาอังกฤษ",
    "เกมท่องศัพท์",
    "แอปท่องศัพท์",
    "Oxford 3000",
    "คำศัพท์ CEFR A1 A2 B1 B2 C1",
    "คำศัพท์ TOEIC",
    "คำศัพท์ท่องเที่ยว",
    "คำศัพท์โรงแรม",
    "กริยา 3 ช่อง",
    "เติมคำในประโยคภาษาอังกฤษ",
    "ฝึกฟังภาษาอังกฤษ",
    "flashcard ภาษาอังกฤษ",
    "Kindee Vocab",
  ],
  authors: [{ name: "Kindee Vocab" }],
  creator: "Kindee Vocab",
  publisher: "Kindee Vocab",
  openGraph: {
    title: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG ระดับ CEFR A1–C1",
    description:
      "ฝึกจำคำศัพท์ภาษาอังกฤษ Oxford 3000, TOEIC, ท่องเที่ยว และกริยา 3 ช่อง ผ่านมินิเกม RPG, Fill in the Blank, ฝึกฟัง และระบบ SRS เล่นฟรีได้เลย!",
    url: APP_URL,
    type: "website",
    locale: "th_TH",
    siteName: "Kindee Vocab",
    images: [
      {
        url: "/assets/logos/logo.png",
        width: 512,
        height: 512,
        alt: "Kindee Vocab — Pixel RPG English Vocabulary",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG",
    description:
      "ฝึกศัพท์ Oxford 3000, TOEIC, ท่องเที่ยว และกริยา 3 ช่อง ผ่านเกม RPG, เติมคำในประโยค และฝึกฟัง ฟรี!",
    images: ["/assets/logos/logo.png"],
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      "max-image-preview": "large",
      "max-snippet": -1,
    },
  },
  icons: {
    icon: [
      { url: "/assets/logos/book-icon.png", type: "image/png", sizes: "512x512" },
    ],
    shortcut: "/assets/logos/book-icon.png",
    apple: "/assets/logos/book-icon.png",
  },
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#ffffff" },
    { media: "(prefers-color-scheme: dark)", color: "#000000" },
  ],
};
export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="th" suppressHydrationWarning>
      <body
        className={`${ibmPlexThaiLooped.variable} ${geistSans.variable} ${geistMono.variable} antialiased`}
      >
        <ThemeProvider
          attribute="class"
          defaultTheme="system"
          enableSystem
          disableTransitionOnChange
        >
          <NextTopLoader color="#f59e0b" height={3} showSpinner={false} />
          <AlertProvider>
            {children}
          </AlertProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
