import { Metadata } from 'next';
import { serverApi } from '@/lib/api/server';
import { notFound } from 'next/navigation';
import Link from 'next/link';
import { VocabListClient } from './VocabListClient';
import { CategoryDropdown } from './CategoryDropdown';
import { NavigationMenu } from '@/components/navigation-menu';
import { Suspense } from 'react';

function getCategoryInfo(category: string) {
  const cat = category.toLowerCase();
  if (cat === 'oxford3000') {
    return {
      displayCategory: 'Oxford 3000',
      seoDescription: 'เรียนรู้และท่องคำศัพท์ภาษาอังกฤษหมวด Oxford 3000 ที่ใช้บ่อยที่สุด พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยค เพิ่มเข้าคลังคำศัพท์ของคุณได้ทันทีบน Kindee Vocab',
      pageDescription: 'คำศัพท์ภาษาอังกฤษหมวด Oxford 3000 ที่รวบรวมมาให้คุณท่องและเพิ่มเข้าคลังส่วนตัวได้ง่ายๆ',
      keywords: ['Oxford 3000', 'คำศัพท์ Oxford 3000', 'คำศัพท์ภาษาอังกฤษ 3000 คำ', 'ศัพท์ภาษาอังกฤษพื้นฐาน', 'ท่องศัพท์', 'เรียนภาษาอังกฤษ', 'Kindee Vocab']
    };
  } else if (cat === 'irregular-verbs') {
    return {
      displayCategory: 'Irregular Verbs (กริยา 3 ช่อง)',
      seoDescription: 'เรียนรู้และท่องกริยา 3 ช่องภาษาอังกฤษ (Irregular Verbs) ที่ใช้บ่อยที่สุด พร้อมความหมายภาษาไทย V2, V3 และตัวอย่างประโยค เพิ่มเข้าคลังคำศัพท์ของคุณได้ทันทีบน Kindee Vocab',
      pageDescription: 'รวบรวมคำกริยา 3 ช่อง (Irregular Verbs) ที่ใช้บ่อยที่สุด พร้อมความหมายภาษาไทย V2, V3 และช่องที่ 1 ให้คุณท่องจำและเพิ่มเข้าคลังส่วนตัวได้ง่ายๆ',
      keywords: ['กริยา 3 ช่อง', 'Irregular Verbs', 'ท่องกริยา 3 ช่อง', 'v1 v2 v3', 'ไวยากรณ์ภาษาอังกฤษ', 'คำศัพท์ภาษาอังกฤษ', 'Kindee Vocab']
    };
  } else if (cat === 'business') {
    return {
      displayCategory: 'Business (หมวดธุรกิจ)',
      seoDescription: 'เรียนรู้และท่องคำศัพท์ภาษาอังกฤษหมวดธุรกิจ (Business) ที่ใช้บ่อยในการทำงานและการบริหารงาน พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยค บน Kindee Vocab',
      pageDescription: 'รวบรวมคำศัพท์ภาษาอังกฤษหมวดธุรกิจและการทำงาน (Business English) ที่ใช้บ่อยในการทำงานจริง ให้คุณเรียนรู้และทบทวนได้ง่ายๆ',
      keywords: ['Business English', 'คำศัพท์หมวดธุรกิจ', 'ศัพท์ภาษาอังกฤษสำหรับคนทำงาน', 'ศัพท์ธุรกิจ', 'คำศัพท์ภาษาอังกฤษ', 'Kindee Vocab']
    };
  } else if (cat === 'toeic') {
    return {
      displayCategory: 'TOEIC (คำศัพท์เตรียมสอบ TOEIC)',
      seoDescription: 'รวมคำศัพท์ภาษาอังกฤษสำหรับสอบ TOEIC ที่ออกสอบบ่อยที่สุด คัดสรรคำศัพท์สำคัญในชีวิตการทำงานและธุรกิจ พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยค บน Kindee Vocab',
      pageDescription: 'รวบรวมคำศัพท์ภาษาอังกฤษสำหรับเตรียมสอบ TOEIC ที่พบบ่อยในข้อสอบจริง เหมาะสำหรับการเตรียมตัวสอบ อัปคะแนน และใช้ในการทำงาน',
      keywords: ['คำศัพท์ TOEIC', 'เตรียมสอบ TOEIC', 'ศัพท์ TOEIC ออกบ่อย', 'TOEIC vocabulary', 'ติวสอบ TOEIC', 'คำศัพท์ภาษาอังกฤษ', 'Kindee Vocab']
    };
  } else if (cat === 'food') {
    return {
      displayCategory: 'Food & Dining (หมวดอาหารและเครื่องดื่ม)',
      seoDescription: 'เรียนรู้และท่องคำศัพท์ภาษาอังกฤษหมวดอาหารและเครื่องดื่ม (Food & Dining) พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยคที่ใช้จริงในชีวิตประจำวัน บน Kindee Vocab',
      pageDescription: 'รวบรวมคำศัพท์ภาษาอังกฤษหมวดอาหาร วัตถุดิบ รสชาติ และการสั่งอาหาร พร้อมตัวอย่างประโยคจริงที่คนใช้พูดกัน ให้คุณท่องและนำไปใช้ได้ทันที',
      keywords: ['คำศัพท์หมวดอาหาร', 'ศัพท์อาหารภาษาอังกฤษ', 'Food vocabulary', 'คำศัพท์ร้านอาหาร', 'การสั่งอาหารภาษาอังกฤษ', 'คำศัพท์ภาษาอังกฤษ', 'Kindee Vocab']
    };
  } else if (cat === 'travel') {
    return {
      displayCategory: 'Travel & Hotel (หมวดท่องเที่ยวและโรงแรม)',
      seoDescription: 'เรียนรู้และท่องคำศัพท์ภาษาอังกฤษหมวดท่องเที่ยว สนามบิน และโรงแรม (Travel & Hotel) พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยคที่ใช้จริงเวลาเดินทาง บน Kindee Vocab',
      pageDescription: 'รวบรวมคำศัพท์ภาษาอังกฤษสำหรับการเดินทาง สนามบิน การจองโรงแรม การคมนาคม และการท่องเที่ยวต่างประเทศ พร้อมตัวอย่างประโยคใช้งานจริง',
      keywords: ['คำศัพท์ท่องเที่ยว', 'คำศัพท์โรงแรม', 'คำศัพท์สนามบิน', 'Travel vocabulary', 'Hotel English', 'ภาษาอังกฤษท่องเที่ยว', 'Kindee Vocab']
    };
  }
  return {
    displayCategory: category,
    seoDescription: `เรียนรู้และท่องคำศัพท์ภาษาอังกฤษหมวด ${category} ที่ใช้บ่อยที่สุด พร้อมความหมายภาษาไทย ชนิดของคำ และตัวอย่างประโยค เพิ่มเข้าคลังคำศัพท์ของคุณได้ทันทีบน Kindee Vocab`,
    pageDescription: `คำศัพท์ภาษาอังกฤษหมวด ${category} ที่รวบรวมมาให้คุณท่องและเพิ่มเข้าคลังส่วนตัวได้ง่ายๆ`,
    keywords: [category, `คำศัพท์หมวด ${category}`, 'คำศัพท์ภาษาอังกฤษ', 'ท่องศัพท์', 'Kindee Vocab']
  };
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ category: string }>
}): Promise<Metadata> {
  const resolvedParams = await params;
  const category = resolvedParams.category;
  const baseUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://kindee-vocab.vercel.app';

  const { displayCategory, seoDescription, keywords } = getCategoryInfo(category);
  const title = `คลังคำศัพท์หมวด ${displayCategory} พร้อมความหมายภาษาไทยและตัวอย่างประโยค`;
  const pageUrl = `${baseUrl}/learn/${encodeURIComponent(category)}`;

  return {
    title,
    description: seoDescription,
    keywords,
    alternates: {
      canonical: pageUrl,
    },
    openGraph: {
      title: `${title} | Kindee Vocab`,
      description: seoDescription,
      url: pageUrl,
      type: 'website',
      locale: 'th_TH',
      siteName: 'Kindee Vocab',
      images: [
        {
          url: '/assets/logos/logo.png',
          width: 512,
          height: 512,
          alt: `Kindee Vocab - คลังคำศัพท์หมวด ${displayCategory}`,
        },
      ],
    },
    twitter: {
      card: 'summary',
      title: `${title} | Kindee Vocab`,
      description: seoDescription,
      images: ['/assets/logos/logo.png'],
    },
  };
}

export default async function LearnCategoryPage({
  params,
}: {
  params: Promise<{ category: string }>
}) {
  const resolvedParams = await params;
  const category = resolvedParams.category;

  // Fetch all tags dynamically from Go API
  const tagsRes = await serverApi.getPublicTags();
  const tags = tagsRes.data || [];

  const categoryExists = tags?.some((t: any) => t.name.toLowerCase() === category.toLowerCase());
  
  if (!categoryExists) {
    notFound();
  }

  const { displayCategory, pageDescription } = getCategoryInfo(category);
  const baseUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://kindee-vocab.vercel.app';
  const pageUrl = `${baseUrl}/learn/${encodeURIComponent(category)}`;

  const breadcrumbJsonLd = {
    "@context": "https://schema.org",
    "@type": "BreadcrumbList",
    itemListElement: [
      {
        "@type": "ListItem",
        position: 1,
        name: "หน้าแรก",
        item: baseUrl,
      },
      {
        "@type": "ListItem",
        position: 2,
        name: `คลังคำศัพท์ ${displayCategory}`,
        item: pageUrl,
      },
    ],
  };

  return (
    <div className="min-h-screen">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(breadcrumbJsonLd) }}
      />
      {/* Navigation & Back Buttons */}
      <header className="sticky top-0 z-50 bg-white/80 dark:bg-black/80 backdrop-blur-md border-b mb-8 shadow-sm">
        <div className="container mx-auto max-w-5xl px-4 py-3 md:px-8 flex justify-between items-center gap-4">
          <NavigationMenu />

          {/* Category Selector (Hamburger) */}
          <div>
            <CategoryDropdown tags={tags || []} category={category} />
          </div>
        </div>
      </header>

      <div className="container mx-auto px-4 md:px-8 max-w-5xl pb-10">
        <div className="mb-10 text-center">
          <h1 className="text-4xl font-bold tracking-tight mb-4 text-primary">
            คลังคำศัพท์ {displayCategory}
          </h1>
          <p className="text-lg text-muted-foreground max-w-2xl mx-auto">
            {pageDescription}
          </p>
        </div>

        <Suspense fallback={
          <div className="flex flex-col items-center justify-center py-20 text-muted-foreground gap-4">
            <div className="animate-spin rounded-full h-12 w-12 border-t-4 border-b-4 border-amber-500"></div>
            <p className="text-lg font-medium animate-pulse">กำลังโหลด...</p>
          </div>
        }>
          <VocabFetcher category={category} />
        </Suspense>
      </div>
    </div>
  );
}

// Server Component for fetching vocabulary directly from Go API (cached in-memory on Go API)
async function VocabFetcher({ category }: { category: string }) {
  const res = await serverApi.getPublicWords(category);
  const allWords = res.success && res.data ? res.data : [];
  if (!res.success) {
    console.error("Error fetching public words (will recover on client):", res.error);
  }
  return <VocabListClient words={allWords} category={category} />;
}

