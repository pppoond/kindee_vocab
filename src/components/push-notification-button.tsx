"use client"

import { useCallback, useEffect, useState } from "react"
import { apiClient } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { BellOff, BellRing, Loader2, Send, Smartphone } from "lucide-react"
import { useAlert } from "@/components/alert-provider"

function urlBase64ToUint8Array(base64String: string): Uint8Array<ArrayBuffer> {
  const padding = "=".repeat((4 - (base64String.length % 4)) % 4)
  const base64 = (base64String + padding).replace(/-/g, "+").replace(/_/g, "/")
  const rawData = window.atob(base64)
  const buffer = new ArrayBuffer(rawData.length)
  const outputArray = new Uint8Array(buffer)
  for (let i = 0; i < rawData.length; ++i) {
    outputArray[i] = rawData.charCodeAt(i)
  }
  return outputArray
}

function arrayBufferToBase64Url(buffer: ArrayBuffer | null): string {
  if (!buffer) return ""
  const bytes = new Uint8Array(buffer)
  let binary = ""
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return window
    .btoa(binary)
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "")
}

export function PushNotificationSetting() {
  const [supported, setSupported] = useState(false)
  const [isIOSNotStandalone, setIsIOSNotStandalone] = useState(false)
  const [permission, setPermission] = useState<NotificationPermission>("default")
  const [isDeviceSubscribed, setIsDeviceSubscribed] = useState(false)
  const [serverEnabled, setServerEnabled] = useState(true)
  const [deviceCount, setDeviceCount] = useState(0)
  const [loading, setLoading] = useState(false)
  const [testing, setTesting] = useState(false)
  const { showAlert } = useAlert()

  const syncStatus = useCallback(async () => {
    if (typeof window === "undefined") return

    const ua = navigator.userAgent || ""
    const isIOS = /iPad|iPhone|iPod/.test(ua)
    const isStandalone =
      window.matchMedia?.("(display-mode: standalone)").matches ||
      (navigator as unknown as { standalone?: boolean }).standalone === true

    setIsIOSNotStandalone(isIOS && !isStandalone)

    const hasPushSupport =
      "serviceWorker" in navigator &&
      "PushManager" in window &&
      "Notification" in window

    setSupported(hasPushSupport)
    if (hasPushSupport) {
      setPermission(Notification.permission)
      try {
        const reg = await navigator.serviceWorker.getRegistration()
        if (reg) {
          const existing = await reg.pushManager.getSubscription()
          setIsDeviceSubscribed(!!existing)
        }
      } catch {
        // ignore
      }
    }

    const res = await apiClient.getPushStatus()
    if (res.success && res.data) {
      setServerEnabled(res.data.enabled)
      setDeviceCount(res.data.device_count)
    }
  }, [])

  useEffect(() => {
    syncStatus()
  }, [syncStatus])

  const handleSubscribe = async () => {
    if (!supported) {
      showAlert("เบราว์เซอร์นี้ยังไม่รองรับการแจ้งเตือนแบบ Web Push", { type: "error" })
      return
    }
    setLoading(true)
    try {
      const perm = await Notification.requestPermission()
      setPermission(perm)
      if (perm !== "granted") {
        throw new Error("คุณยังไม่ได้อนุญาตการแจ้งเตือนในเบราว์เซอร์")
      }

      const keyRes = await apiClient.getVapidPublicKey()
      if (!keyRes.success || !keyRes.data?.public_key) {
        throw new Error("ระบบแจ้งเตือนฝั่งเซิร์ฟเวอร์ยังไม่พร้อมใช้งาน")
      }

      const registration = await navigator.serviceWorker.ready
      let subscription = await registration.pushManager.getSubscription()

      if (!subscription) {
        subscription = await registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: urlBase64ToUint8Array(keyRes.data.public_key),
        })
      }

      const p256dh = arrayBufferToBase64Url(subscription.getKey("p256dh"))
      const auth = arrayBufferToBase64Url(subscription.getKey("auth"))

      const saveRes = await apiClient.subscribePush({
        endpoint: subscription.endpoint,
        p256dh,
        auth,
        user_agent: navigator.userAgent,
      })
      if (!saveRes.success) {
        throw new Error(saveRes.error || "บันทึกการแจ้งเตือนไม่สำเร็จ")
      }

      setIsDeviceSubscribed(true)
      await syncStatus()
      showAlert("เปิดแจ้งเตือนกันลืม Streak เรียบร้อยแล้ว! 🔔", { type: "success" })
    } catch (err: any) {
      showAlert(err.message || "เปิดแจ้งเตือนไม่สำเร็จ", { type: "error" })
    } finally {
      setLoading(false)
    }
  }

  const handleUnsubscribe = async () => {
    setLoading(true)
    try {
      const registration = await navigator.serviceWorker.getRegistration()
      const subscription = registration
        ? await registration.pushManager.getSubscription()
        : null

      if (subscription) {
        await apiClient.unsubscribePush(subscription.endpoint)
        await subscription.unsubscribe()
      }

      setIsDeviceSubscribed(false)
      await syncStatus()
      showAlert("ปิดแจ้งเตือนบนอุปกรณ์นี้แล้ว", { type: "success" })
    } catch (err: any) {
      showAlert(err.message || "ปิดแจ้งเตือนไม่สำเร็จ", { type: "error" })
    } finally {
      setLoading(false)
    }
  }

  const handleTest = async () => {
    setTesting(true)
    try {
      const res = await apiClient.sendTestPush()
      if (!res.success) {
        throw new Error(res.error || "ส่งแจ้งเตือนทดสอบไม่สำเร็จ")
      }
      showAlert("ส่งแจ้งเตือนทดสอบแล้ว! เช็คแถบแจ้งเตือนของเครื่องได้เลย", {
        type: "success",
      })
    } catch (err: any) {
      showAlert(err.message, { type: "error" })
    } finally {
      setTesting(false)
    }
  }

  return (
    <div className="rounded-2xl border border-zinc-200 dark:border-zinc-800 bg-muted/30 p-3.5 space-y-3">
      <div className="flex items-start justify-between gap-3">
        <div className="space-y-0.5">
          <p className="text-sm font-bold flex items-center gap-1.5">
            <BellRing className="h-4 w-4 text-amber-500" />
            แจ้งเตือนกันลืมต่อ Streak (PWA)
          </p>
          <p className="text-xs text-muted-foreground">
            เตือนทุกวันเวลา 06:00 น. และ 20:00 น. เฉพาะวันที่ยังไม่ได้เข้ามาเล่น (ไม่บังคับ)
          </p>
        </div>
        <span
          className={`mt-1 inline-flex h-2.5 w-2.5 shrink-0 rounded-full ${
            isDeviceSubscribed
              ? "bg-emerald-500 shadow-[0_0_8px_rgba(16,185,129,0.8)]"
              : "bg-zinc-400"
          }`}
          title={isDeviceSubscribed ? "เปิดใช้งานแล้ว" : "ปิดอยู่"}
        />
      </div>

      {isIOSNotStandalone && (
        <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 p-2.5 text-[11px] leading-relaxed text-amber-800 dark:text-amber-200 flex gap-2">
          <Smartphone className="h-3.5 w-3.5 shrink-0 mt-0.5 text-amber-500" />
          <p>
            <strong>iPhone / iPad:</strong> กด <strong>Share</strong> →{" "}
            <strong>Add to Home Screen</strong> แล้วเปิดจากแอปบนหน้าจอหลักก่อนจึงจะเปิดแจ้งเตือนได้
          </p>
        </div>
      )}

      {!isIOSNotStandalone && !supported && (
        <p className="text-[11px] text-muted-foreground">
          เบราว์เซอร์หรือโหมดนี้ยังไม่รองรับ Web Push Notification
        </p>
      )}

      {permission === "denied" && (
        <p className="text-[11px] text-rose-600 dark:text-rose-400">
          เบราว์เซอร์บล็อกการแจ้งเตือนไว้ กรุณาอนุญาต Notifications ที่ไอคอนตั้งค่าข้างแถบ URL
        </p>
      )}

      <div className="flex flex-wrap items-center gap-2">
        {isDeviceSubscribed ? (
          <>
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={handleTest}
              disabled={testing || loading || !serverEnabled}
              className="rounded-full text-xs gap-1.5 border-amber-500/40 text-amber-600 dark:text-amber-400"
            >
              {testing ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Send className="h-3.5 w-3.5" />
              )}
              ทดสอบส่งแจ้งเตือน
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={handleUnsubscribe}
              disabled={loading || testing}
              className="rounded-full text-xs gap-1.5 text-muted-foreground"
            >
              {loading ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <BellOff className="h-3.5 w-3.5" />
              )}
              ปิดแจ้งเตือน ({Math.max(1, deviceCount)} เครื่อง)
            </Button>
          </>
        ) : (
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={handleSubscribe}
            disabled={loading || !supported || !serverEnabled || permission === "denied"}
            className="rounded-full text-xs gap-1.5 border-emerald-500/40 text-emerald-600 dark:text-emerald-400 hover:bg-emerald-500/10"
          >
            {loading ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <BellRing className="h-3.5 w-3.5" />
            )}
            เปิดรับแจ้งเตือนบนเครื่องนี้
          </Button>
        )}
      </div>
    </div>
  )
}
