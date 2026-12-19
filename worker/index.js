// Custom Service Worker handlers bundled into public/sw.js by @ducanh2912/next-pwa

self.addEventListener("push", (event) => {
  let data = {
    title: "Kindee Vocab",
    body: "ได้เวลามาฝึกคำศัพท์และรักษา Streak แล้ว!",
    url: "/dashboard",
    tag: "kindee-vocab",
  };

  if (event.data) {
    try {
      const parsed = event.data.json();
      data = { ...data, ...parsed };
    } catch {
      const text = event.data.text();
      if (text) data.body = text;
    }
  }

  event.waitUntil(
    self.registration.showNotification(data.title, {
      body: data.body,
      icon: "/assets/logos/logo.png",
      badge: "/assets/logos/logo.png",
      tag: data.tag || "kindee-vocab",
      renotify: true,
      data: { url: data.url || "/dashboard" },
    })
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const targetUrl =
    (event.notification.data && event.notification.data.url) || "/dashboard";

  event.waitUntil(
    self.clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then((clientList) => {
        for (const client of clientList) {
          if ("focus" in client) {
            if ("navigate" in client) {
              client.navigate(targetUrl).catch(() => {});
            }
            return client.focus();
          }
        }
        if (self.clients.openWindow) {
          return self.clients.openWindow(targetUrl);
        }
      })
  );
});
