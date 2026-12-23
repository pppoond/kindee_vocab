import { Metadata } from "next"
import { LandingClient } from "./LandingClient"

const APP_URL =
  process.env.NEXT_PUBLIC_APP_URL || "https://kindee-vocab.vercel.app"

export const metadata: Metadata = {
  title: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG ระดับ CEFR A1–C1 เล่นฟรี",
  description:
    "ฝึกคำศัพท์ภาษาอังกฤษให้จำแม่นแบบไม่น่าเบื่อกับ Kindee Vocab! รวมคลัง Oxford 3000, TOEIC, ท่องเที่ยว-โรงแรม และกริยา 3 ช่อง พร้อมเกมสู้มอนสเตอร์ เติมคำในประโยค ฝึกฟัง และระบบทบทวน SRS",
  keywords: [
    "เกมท่องศัพท์ภาษาอังกฤษ",
    "คำศัพท์ภาษาอังกฤษ",
    "Oxford 3000",
    "คำศัพท์ TOEIC",
    "คำศัพท์ท่องเที่ยว",
    "กริยา 3 ช่อง",
    "เติมคำในประโยค",
    "CEFR A1 A2 B1 B2 C1",
    "Kindee Vocab",
  ],
  alternates: {
    canonical: APP_URL,
  },
  openGraph: {
    title: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG ระดับ CEFR A1–C1",
    description:
      "สู้มอนสเตอร์ด้วยคำศัพท์ Oxford 3000, TOEIC, ท่องเที่ยว และกริยา 3 ช่อง พร้อมโหมดเติมคำในประโยค ฝึกฟัง และระบบ SRS เล่นฟรีได้เลย!",
    url: APP_URL,
    images: [
      {
        url: "/assets/logos/logo.png",
        width: 512,
        height: 512,
        alt: "Kindee Vocab Logo",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "Kindee Vocab — เกมท่องคำศัพท์ภาษาอังกฤษ RPG",
    description:
      "ฝึกศัพท์ Oxford 3000, TOEIC, ท่องเที่ยว และกริยา 3 ช่อง ผ่านมินิเกม RPG, Fill in the Blank และฝึกฟัง ฟรี!",
    images: ["/assets/logos/logo.png"],
  },
}

const jsonLd = {
  "@context": "https://schema.org",
  "@type": "WebApplication",
  name: "Kindee Vocab",
  url: APP_URL,
  description:
    "เว็บและแอป PWA ฝึกคำศัพท์ภาษาอังกฤษผ่านเกม Pixel RPG รวมคลังศัพท์ Oxford 3000, TOEIC, ท่องเที่ยว-โรงแรม, ธุรกิจ และกริยา 3 ช่อง พร้อมระบบ CEFR และ SRS",
  applicationCategory: "EducationalApplication",
  operatingSystem: "Web, iOS, Android",
  inLanguage: ["th", "en"],
  offers: {
    "@type": "Offer",
    price: "0",
    priceCurrency: "THB",
  },
}

export default function Page() {
  return (
    <>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
      />
      <LandingClient />
    </>
  )
}
