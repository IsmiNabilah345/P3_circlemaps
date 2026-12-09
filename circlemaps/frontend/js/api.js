(function () {
  const BASE_URL = "http://localhost:8080/api/v1";
  const ENABLE_DEMO_SIMULATION = true;
  const INDONESIAN_TRANSLATIONS = {
    "Every Item Has a Next Destination": "Setiap Barang Punya Tujuan Berikutnya",
    "Home": "Beranda",
    "Home - CircleMaps": "Beranda - CircleMaps",
    "Map": "Peta",
    "Maps & Circular Hubs - CircleMaps": "Peta & Pusat Sirkular - CircleMaps",
    "Scan Item": "Pindai Barang",
    "Scan an Item": "Pindai Barang",
    "Scan Item - CircleMaps": "Pindai Barang - CircleMaps",
    "History": "Riwayat",
    "History - CircleMaps": "Riwayat - CircleMaps",
    "Notifications": "Notifikasi",
    "Notifications - CircleMaps": "Notifikasi - CircleMaps",
    "Profile": "Profil",
    "Profile & Settings - CircleMaps": "Profil & Pengaturan - CircleMaps",
    "User": "Pengguna",
    "Log Out": "Keluar",
    "Help & Support": "Bantuan & Dukungan",
    "Language": "Bahasa",
    "Edit Profile": "Edit Profil",
    "CircleMaps Member": "Anggota CircleMaps",
    "My Saved Places": "Tempat Tersimpan",
    "About CircleMaps": "Tentang CircleMaps",
    "Details →": "Detail →",
    "Saved Changes": "Perubahan Tersimpan",
    "Your Information Saved": "Informasi Anda tersimpan",
    "Manage your account and keep building a cleaner, greener tomorrow.": "Kelola akun Anda dan wujudkan masa depan yang lebih bersih dan hijau.",
    "Your Impact So Far": "Dampak Anda Sejauh Ini",
    "Items Scanned": "Barang Dipindai",
    "Circulated": "Disirkulasikan",
    "Diverted": "Dialihkan",
    "Nearby Circular Places": "Tempat Sirkular Terdekat",
    "No nearby circular places found.": "Tidak ada tempat sirkular di dekat Anda.",
    "See Map": "Lihat Peta",
    "Your Circular Score": "Skor Sirkular Anda",
    "Your Impact": "Dampak Anda",
    "Waste Diverted": "Sampah Dialihkan",
    "CO₂ Saved": "CO₂ Dihemat",
    "Items Circulated": "Barang Disirkulasikan",
    "You're making a bigger impact!": "Dampak Anda semakin besar!",
    "Ready to give your items a next destination?": "Siap memberi barang Anda tujuan berikutnya?",
    "Give it a": "Beri barang Anda",
    "next life.": "kehidupan baru.",
    "Scan an item and discover its best circular destination.": "Pindai barang dan temukan tujuan sirkular terbaiknya.",
    "Donate": "Donasi",
    "Repair": "Perbaiki",
    "Recycle": "Daur Ulang",
    "Sell": "Jual",
    "Scan an item": "Pindai barang",
    "AI Insight": "Wawasan AI",
    "You have": "Anda memiliki",
    "that may still have value. Let's find them a new destination.": "yang masih bernilai. Mari temukan tujuan baru untuk barang tersebut.",
    "Explore": "Jelajahi",
    "Nearby Circular Places": "Tempat Sirkular Terdekat",
    "AI Circle Assistant": "Asisten AI Circle",
    "Ask tips on sorting & recycling": "Tanyakan tips memilah dan mendaur ulang",
    "Personalized tips from your CircleMaps data": "Tips personal berdasarkan data CircleMaps Anda",
    "Hi! Ask me about your circular impact or nearby places to donate, repair, sell, or recycle.": "Hai! Tanyakan dampak sirkular Anda atau tempat terdekat untuk donasi, perbaikan, jual, atau daur ulang.",
    "Finding a helpful answer...": "Sedang mencari jawaban...",
    "Ask a question...": "Tanyakan sesuatu...",
    "Your message": "Pesan Anda",
    "Scan Your Item": "Pindai Barang Anda",
    "Scan today, a cleaner tomorrow — use your webcam or pick an image from your gallery.": "Pindai hari ini, esok lebih bersih — gunakan webcam atau pilih gambar dari galeri.",
    "Ready to Scan": "Siap Memindai",
    "Upload Photo": "Unggah Foto",
    "Scan Item Now": "Pindai Barang Sekarang",
    "Use Webcam": "Gunakan Webcam",
    "Quick Gallery": "Galeri Cepat",
    "Recents": "Terbaru",
    "Favorites": "Favorit",
    "Albums": "Album",
    "Use This Photo": "Gunakan Foto Ini",
    "Scan Result": "Hasil Pemindaian",
    "Nearby Places": "Tempat Terdekat",
    "What can you do with this item?": "Apa yang dapat Anda lakukan dengan barang ini?",
    "We couldn't recognize this item yet": "Barang ini belum dapat dikenali",
    "History": "Riwayat",
    "Track your scanned items and see their next destination.": "Lacak barang yang dipindai dan lihat tujuan berikutnya.",
    "Search scanned items...": "Cari barang yang dipindai...",
    "Recent Activity": "Aktivitas Terbaru",
    "No notifications yet.": "Belum ada notifikasi.",
    "Notifications could not be loaded.": "Notifikasi tidak dapat dimuat.",
    "Activity history could not be loaded.": "Riwayat aktivitas tidak dapat dimuat.",
    "Notifications": "Notifikasi",
    "Stay updated with your impact": "Ikuti perkembangan dampak Anda",
    "Mark all as read": "Tandai semua telah dibaca",
    "Today": "Hari Ini",
    "Earlier": "Sebelumnya",
    "This Week": "Minggu Ini",
    "New Drop-off Location Nearby": "Lokasi Penyerahan Baru di Dekat Anda",
    "Don't Forget Your Saved Item": "Jangan Lupakan Barang Tersimpan Anda",
    "Scan Successful!": "Pemindaian Berhasil!",
    "New Article for You": "Artikel Baru untuk Anda",
    "Complete Your Next Scan": "Selesaikan Pemindaian Berikutnya",
    "You Earned a Badge!": "Anda Mendapatkan Lencana!",
    "New Place Added Near You": "Tempat Baru Ditambahkan di Dekat Anda",
    "Special Update": "Pembaruan Khusus",
    "Place Saved Successfully": "Tempat Berhasil Disimpan",
    "Your Circular Score & Impact": "Skor Sirkular & Dampak Anda",
    "Your Circular Score & Impact - CircleMaps": "Skor Sirkular & Dampak - CircleMaps",
    "Small actions, bigger change.": "Langkah kecil, perubahan besar.",
    "Lifetime Environmental Summary": "Ringkasan Dampak Lingkungan",
    "Estimated from saved activities.": "Estimasi berdasarkan aktivitas yang berhasil dialihkan.",
    "Your Impact Over Time": "Dampak Anda dari Waktu ke Waktu",
    "Your Top Actions": "Aksi Utama Anda",
    "Profile": "Profil",
    "Language Settings": "Pengaturan Bahasa",
    "Select your preferred display language across CircleMaps.": "Pilih bahasa tampilan CircleMaps yang Anda inginkan.",
    "Help & Support": "Bantuan & Dukungan",
    "Browse help categories to get the most out of CircleMaps.": "Jelajahi kategori bantuan untuk memaksimalkan CircleMaps.",
    "Getting Started": "Memulai",
    "Learn the basics of using CircleMaps": "Pelajari dasar penggunaan CircleMaps",
    "Scanning & Item Information": "Pemindaian & Informasi Barang",
    "How to scan, understand results, and get tips": "Cara memindai, memahami hasil, dan mendapatkan tips",
    "Circular Places": "Tempat Sirkular",
    "Find repair, recycling, donation, and reuse hubs": "Temukan tempat perbaikan, daur ulang, donasi, dan guna ulang",
    "Account & Membership": "Akun & Keanggotaan",
    "Manage your account, subscription, and preferences": "Kelola akun, langganan, dan preferensi Anda",
    "Technical Support": "Dukungan Teknis",
    "Troubleshoot common app or map issues": "Atasi masalah umum aplikasi atau peta",
    "Safety & Policy": "Keamanan & Kebijakan",
    "Learn about safety guidelines, privacy, and policies": "Pelajari panduan keamanan, privasi, dan kebijakan",
    "Welcome Back": "Selamat Datang Kembali",
    "Login - CircleMaps": "Masuk - CircleMaps",
    "Register - CircleMaps": "Daftar - CircleMaps",
    "Enter your email": "Masukkan email Anda",
    "Enter your password": "Masukkan kata sandi Anda",
    "Create Your Account": "Buat Akun Anda",
    "Enter your full name": "Masukkan nama lengkap Anda",
    "Create a password": "Buat kata sandi",
    "Confirm your password": "Konfirmasi kata sandi",
    "Search places, categories, or areas...": "Cari tempat, kategori, atau area...",
    "Filter Places": "Filter Tempat",
    "Accepts": "Menerima",
    "About": "Tentang",
    "Great Job!": "Kerja Bagus!",
    "Open Now": "Buka Sekarang",
    "Closed": "Tutup",
    "Open": "Buka",
    "Share Impact": "Bagikan Dampak",
    "Confirm Arrival": "Konfirmasi Tiba",
    "Points Earned": "Poin Didapat",
    "Higher impact than last month!": "Dampak lebih tinggi dibanding bulan lalu!",
    "Log In": "Masuk",
    "Get Started": "Mulai",
    "A Greener Choice Starts with You": "Pilihan yang Lebih Hijau Dimulai dari Anda",
    "CircleMaps - Every Item Has a Next Destination": "CircleMaps - Setiap Barang Punya Tujuan Berikutnya",
    "Preference Questionnaire": "Kuesioner Preferensi",
    "Preference Questionnaire - CircleMaps": "Kuesioner Preferensi - CircleMaps",
    "Send message": "Kirim pesan",
    "Close chat": "Tutup obrolan",
    "Clear history": "Hapus riwayat",
    "Clear chat history": "Hapus riwayat chat",
    "Clear chat history? This cannot be undone.": "Hapus riwayat chat? Tindakan ini tidak dapat dibatalkan.",
    "Chat history could not be loaded. Please try again.": "Riwayat chat tidak dapat dimuat. Silakan coba lagi.",
    "Chat history could not be cleared. Please try again.": "Riwayat chat tidak dapat dihapus. Silakan coba lagi.",
    "Small Decisions.": "Keputusan Kecil.",
    "A Bigger Tomorrow.": "Masa Depan Lebih Baik.",
    "Small Steps. A Bigger Tomorrow.": "Langkah Kecil. Masa Depan Lebih Baik.",
    "3 Main Features": "3 Fitur Utama",
    "Item Destinations": "Destinasi Barang",
    "Explore Map": "Eksplor Peta",
    "Eksplor Peta": "Jelajahi Peta",
    "What is your main goal in": "Apa tujuan utama Anda dalam",
    "Preferences Saved!": "Preferensi Tersimpan!",
    "All": "Semua",
    "Updates": "Pembaruan",
    "Reminders": "Pengingat",
    "Activities": "Aktivitas",
    "Sort by:": "Urutkan:",
    "Newest": "Terbaru",
    "Oldest": "Terlama",
    "items": "barang",
    "Item Name": "Nama Barang",
    "Donated": "Didonasikan",
    "Destination Hub": "Pusat Tujuan",
    "View Destination on Map": "Lihat Tujuan di Peta",
    "View on Map": "Lihat di Peta",
    "Close": "Tutup",
    "Chat": "Chat",
    "Open chat": "Buka obrolan",
    "Identifying...": "Mengidentifikasi...",
    "from last month": "dari bulan lalu",
    "out of 1,000": "dari 1.000",
    "Great Progress!": "Perkembangan Hebat!",
    "You're making a positive impact!": "Anda memberikan dampak positif!",
    "Items Diverted from Landfill": "Barang yang Dialihkan dari TPA",
    "See how your actions create a better tomorrow.": "Lihat bagaimana tindakan Anda menciptakan masa depan yang lebih baik.",
    "This Month": "Bulan Ini",
    "Last Month": "Bulan Lalu",
    "Week 1": "Minggu 1",
    "Week 2": "Minggu 2",
    "Week 3": "Minggu 3",
    "Week 4": "Minggu 4",
    "Places Near You (": "Tempat di Dekat Anda (",
    "Radius:": "Radius:",
    "Place Name": "Nama Tempat",
    "reviews": "ulasan",
    "Address": "Alamat",
    "from your location": "dari lokasi Anda",
    "Description goes here.": "Deskripsi akan ditampilkan di sini.",
    "Kertabumi Recycling Center is now available on CircleMaps.": "Kertabumi Recycling Center kini tersedia di CircleMaps.",
    "Kertabumi Recycling Center is ready for your drop-off.": "Kertabumi Recycling Center siap menerima barang Anda.",
    "now": "sekarang",
    "1h ago": "1 jam lalu",
    "3h ago": "3 jam lalu",
    "yesterday": "kemarin",
    "Your item \"T-shirt\" has been identified. Check the results now.": "Barang Anda, \"T-shirt\", telah dikenali. Lihat hasilnya sekarang.",
    "5 Easy Ways to Reduce E-Waste at Home": "5 Cara Mudah Mengurangi Limbah Elektronik di Rumah",
    "Have another unused item? Find its next destination with CircleMaps.": "Punya barang lain yang tidak terpakai? Temukan tujuan berikutnya dengan CircleMaps.",
    "Small actions, bigger impact 🌱": "Langkah kecil, dampak besar 🌱",
    "Keep going! You're making a difference.": "Terus lanjutkan! Anda membawa perubahan.",
    "Free": "Gratis",
    "Verified Account": "Akun Terverifikasi",
    "Change Profile Photo": "Ubah Foto Profil",
    "Personal Information": "Informasi Pribadi",
    "Full Name": "Nama Lengkap",
    "Username / Circular Handle": "Nama Pengguna / Identitas Sirkular",
    "Email Address": "Alamat Email",
    "Phone Number": "Nomor Telepon",
    "Save Changes": "Simpan Perubahan",
    "Email": "Email",
    "Password": "Kata Sandi",
    "Remember me": "Ingat saya",
    "Forgot password?": "Lupa kata sandi?",
    "Login": "Masuk",
    "Log in to continue your circular journey": "Masuk untuk melanjutkan perjalanan sirkular Anda",
    "or continue with": "atau lanjutkan dengan",
    "Back to Home": "Kembali ke Beranda",
    "A More Circular World, Together": "Dunia yang Lebih Sirkular, Bersama",
    "Give Every Item a Second Life": "Berikan Kehidupan Kedua untuk Setiap Barang",
    "Radius Search": "Pencarian Radius",
    "Find drop-off hubs near you": "Temukan pusat penyerahan barang di dekat Anda",
    "Circular Score": "Skor Sirkular",
    "Measure your positive impact": "Ukur dampak positif Anda",
    "Scan • Discover • Reuse • A Greener Tomorrow": "Pindai • Temukan • Gunakan Kembali • Masa Depan Lebih Hijau",
    "Confirm Password": "Konfirmasi Kata Sandi",
    "Matching with nearby circular destinations": "Mencocokkan dengan tujuan sirkular terdekat",
    "Clear Photo • Apparel": "Foto Jelas • Pakaian",
    "Glass Bottles": "Botol Kaca",
    "Blurry Test Sample": "Contoh Uji Buram",
    "Study Books": "Buku Pelajaran",
    "Paper & Education": "Kertas & Pendidikan",
    "Used Laptop": "Laptop Bekas",
    "Electronics": "Elektronik",
    "Here's what we found!": "Ini hasil yang kami temukan!",
    "The photo is too blurry, so we can't identify the item, material, or condition.": "Foto terlalu buram sehingga barang, bahan, atau kondisinya tidak dapat dikenali.",
    "Scan Again": "Pindai Lagi",
    "Open CircleMaps Map": "Buka Peta CircleMaps",
    "See How It Works": "Lihat Cara Kerja",
    "Used Denim Jacket • Good Condition": "Jaket Denim Bekas • Kondisi Baik",
    "3 Easy Steps": "3 Langkah Mudah",
    "CircleMaps Key Features": "Fitur Utama CircleMaps",
    "Designed to help you manage used items wisely and find nearby circular locations.": "Dirancang buat ngebantu kamu ngelola barang bekas secara cerdas dan nemuin lokasi pengelolaan terdekat.",
    "Scan or enter an item you rarely use to identify its material and condition.": "Pindai atau input barang yang udah jarang kamu pakai buat ngenalin jenis material dan kondisi kelayakannya.",
    "The system helps choose the best option for your item: repair, donate, sell, or recycle.": "Sistem ngebantu milihin opsi paling pas buat barangmu — apakah lebih baik diperbaiki, didonasikan, dijual, atau didaur ulang.",
    "Find verified recycling centers, repair shops, and donation centers nearby with the interactive radius map.": "Temukan bank sampah, tempat reparasi, dan pusat donasi terverifikasi di sekitar lokasimu lewat peta interaktif berbasis radius.",
    "Ready to Give Your Item a New Destination?": "Siap Kasih Barangmu Destinasi Baru?",
    "Explore recycling points and circular economy hubs near you now.": "Mulai eksplor titik daur ulang dan pusat circular economy di sekitar lokasimu sekarang juga.",
    "Create a Free Account": "Daftar Akun Gratis",
    "View the Map": "Langsung Lihat Peta",
    "Customize Account": "Kustomisasi Akun",
    "Help us learn about your preferences": "Bantu kami mengenal preferensimu",
    "Main Goal": "Tujuan Utama",
    "Item Habits": "Kebiasaan Barang",
    "Most Important": "Hal Paling Penting",
    "Item Condition": "Kondisi Barang",
    "Distance Priority": "Prioritas Jarak",
    "What is your main goal in using CircleMaps?": "Apa tujuan utama Anda menggunakan CircleMaps?",
    "Choose the option that best describes your goal.": "Pilih opsi yang paling sesuai dengan tujuan Anda.",
    "Get extra money": "Mendapatkan penghasilan tambahan",
    "Reduce waste": "Mengurangi sampah",
    "Help the community": "Membantu komunitas",
    "Save time": "Menghemat waktu",
    "Scan unused items and find their best destination, from repair and donation to resale and recycling nearby.": "Scan barang yang udah nggak terpakai dan temukan destinasi terbaiknya. Mulai dari perbaiki, donasikan, jual kembali, sampai daur ulang di titik terdekat."
  };
  const ENGLISH_TRANSLATIONS = new Map(
    Object.entries(INDONESIAN_TRANSLATIONS).map(([english, indonesian]) => [indonesian, english])
  );
  const TRANSLATABLE_ATTRIBUTES = ["placeholder", "title", "aria-label", "alt"];
  const sourceTextNodes = new WeakMap();
  const sourceAttributes = new WeakMap();
  let activeLanguage = document.documentElement.lang === "id" ? "id" : "en";
  const sourceTitle = document.title;
  let redirectingToLogin = false;
  const USER_DATA_SNAPSHOT_PREFIXES = [
    "circlemaps:home-dashboard:",
    "circlemaps:notifications:",
    "circlemaps:history:",
  ];

  function getLanguage() {
    return localStorage.getItem("app_language") === "id" ? "id" : "en";
  }

  function translateValue(value, language) {
    const trimmed = value.trim();
    if (!trimmed) return value;
    const normalized = trimmed.replace(/\s+/g, " ");
    const leading = value.match(/^\s*/)[0];
    const trailing = value.match(/\s*$/)[0];
    let translated = language === "id"
      ? INDONESIAN_TRANSLATIONS[normalized]
      : ENGLISH_TRANSLATIONS.get(normalized);

    if (!translated && language === "id") {
      const itemCount = normalized.match(/^(\d+) items?$/);
      if (itemCount) translated = `${itemCount[1]} barang`;
    } else if (!translated && language === "en") {
      const itemCount = normalized.match(/^(\d+) barang$/);
      if (itemCount) {
        const count = Number(itemCount[1]);
        translated = `${count} item${count === 1 ? "" : "s"}`;
      }
    }
    if (!translated && language === "id") {
      const greeting = normalized.match(/^Hi,\s*(.+?)\s*👋$/);
      if (greeting) translated = `Hai, ${greeting[1]} 👋`;
    } else if (!translated && language === "en") {
      const greeting = normalized.match(/^Hai,\s*(.+?)\s*👋$/);
      if (greeting) translated = `Hi, ${greeting[1]} 👋`;
    }
    return translated ? `${leading}${translated}${trailing}` : value;
  }

  function translateTextNode(node, language) {
    const parent = node.parentElement;
    if (!parent || parent.closest("script, style, noscript, textarea")) return;
    const currentValue = node.nodeValue;
    let sourceValue = sourceTextNodes.get(node);
    if (sourceValue === undefined || currentValue !== translateValue(sourceValue, activeLanguage)) {
      sourceValue = currentValue;
      sourceTextNodes.set(node, sourceValue);
    }
    const translated = translateValue(sourceValue, language);
    if (translated !== node.nodeValue) node.nodeValue = translated;
  }

  function translateElement(element, language) {
    if (element.nodeType === Node.TEXT_NODE) {
      translateTextNode(element, language);
      return;
    }
    if (element.nodeType !== Node.ELEMENT_NODE) return;

    for (const attribute of TRANSLATABLE_ATTRIBUTES) {
      if (element.hasAttribute(attribute)) {
        let originals = sourceAttributes.get(element);
        if (!originals) {
          originals = new Map();
          sourceAttributes.set(element, originals);
        }
        const currentValue = element.getAttribute(attribute);
        let sourceValue = originals.get(attribute);
        if (sourceValue === undefined || currentValue !== translateValue(sourceValue, activeLanguage)) {
          sourceValue = currentValue;
          originals.set(attribute, sourceValue);
        }
        const translated = translateValue(sourceValue, language);
        if (translated !== currentValue) element.setAttribute(attribute, translated);
      }
    }
    const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
    let node;
    while ((node = walker.nextNode())) translateTextNode(node, language);
  }

  function applyLanguage(language) {
    if (language !== "id" && language !== "en") {
      throw new Error("Language must be 'id' or 'en'.");
    }
    document.documentElement.lang = language;
    document.title = language === "id" ? translateValue(sourceTitle, "id") : sourceTitle;
    if (document.body) translateElement(document.body, language);
    activeLanguage = language;
  }

  function setLanguage(language) {
    if (language !== "id" && language !== "en") {
      throw new Error("Language must be 'id' or 'en'.");
    }
    localStorage.setItem("app_language", language);
    applyLanguage(language);
    window.dispatchEvent(new CustomEvent("circlemaps:languagechange", { detail: { language } }));
  }

  function initializeLanguage() {
    applyLanguage(getLanguage());
    const observer = new MutationObserver(records => {
      const language = getLanguage();
      records.forEach(record => {
        if (record.type === "characterData") {
          translateTextNode(record.target, language);
        } else if (record.type === "attributes") {
          translateElement(record.target, language);
        } else {
          record.addedNodes.forEach(node => translateElement(node, language));
        }
      });
    });
    observer.observe(document.body, {
      attributes: true,
      attributeFilter: TRANSLATABLE_ATTRIBUTES,
      characterData: true,
      childList: true,
      subtree: true,
    });
  }

  function getToken() {
    return localStorage.getItem("token");
  }

  function readStoredUser() {
    try {
      const user = JSON.parse(localStorage.getItem("user") || "{}");
      return user && typeof user === "object" ? user : {};
    } catch {
      return {};
    }
  }

  function getCurrentUser() {
    const user = readStoredUser();
    const names = [
      localStorage.getItem("user_name"),
      user.full_name,
      user.name,
      user.username,
    ];
    const fullName = (names.find(name => typeof name === "string" && name.trim()) || "User").trim();
    const name = fullName.split(/\s+/)[0];
    return {
      name,
      fullName,
      initials: name.charAt(0).toUpperCase() || "U",
    };
  }

  function renderCurrentUser() {
    const { name, fullName, initials } = getCurrentUser();
    const usernameElement = document.getElementById("header-username");
    const avatarElement = document.getElementById("header-avatar");
    const greetingElement = document.getElementById("greeting-name");
    const profileNameElement = document.getElementById("sidebar-name");
    const profileNameInput = document.getElementById("input-fullname");

    if (usernameElement) usernameElement.textContent = name;
    if (avatarElement) avatarElement.textContent = initials;
    if (greetingElement) greetingElement.textContent = `Hi, ${name} 👋`;
    if (profileNameElement) profileNameElement.textContent = fullName;
    if (profileNameInput) profileNameInput.value = fullName;
  }

  function setCurrentUser(user) {
    const storedUser = readStoredUser();
    const currentUser = { ...storedUser, ...user };
    const fullName = [currentUser.full_name, currentUser.name, currentUser.username]
      .find(name => typeof name === "string" && name.trim());

    if (fullName) {
      currentUser.full_name = fullName.trim();
      localStorage.setItem("user_name", currentUser.full_name);
    }
    localStorage.setItem("user", JSON.stringify(currentUser));
    renderCurrentUser();
    return getCurrentUser();
  }

  function clearUserDataSnapshots(userId) {
    try {
      if (userId) {
        USER_DATA_SNAPSHOT_PREFIXES.forEach(prefix => localStorage.removeItem(`${prefix}${userId}`));
        return;
      }

      const keysToRemove = [];
      for (let index = 0; index < localStorage.length; index += 1) {
        const key = localStorage.key(index);
        if (key && USER_DATA_SNAPSHOT_PREFIXES.some(prefix => key.startsWith(prefix))) {
          keysToRemove.push(key);
        }
      }
      keysToRemove.forEach(key => localStorage.removeItem(key));
    } catch (error) {
      console.warn("Could not clear user-specific cached data.", error);
    }
  }

  function clearSession() {
    const user = readStoredUser();
    clearUserDataSnapshots(user.id);
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    localStorage.removeItem("user_name");
  }

  function isTokenCurrent(token) {
    const parts = token.split(".");
    if (parts.length !== 3) return false;

    try {
      const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/");
      const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, "=");
      const payload = JSON.parse(atob(padded));
      return typeof payload.exp === "number"
        && Number.isFinite(payload.exp)
        && payload.exp * 1000 > Date.now();
    } catch {
      return false;
    }
  }

  function redirectToLogin() {
    clearSession();
    if (!redirectingToLogin && !/\/(login|register)\.html$/.test(window.location.pathname)) {
      redirectingToLogin = true;
      window.location.replace("login.html");
    }
  }

  function authRedirectError(message) {
    const error = new Error(message);
    error.code = "AUTH_REDIRECT";
    return error;
  }

  function isAuthRedirectError(error) {
    return Boolean(error && error.code === "AUTH_REDIRECT");
  }

  function sessionChangedError() {
    const error = new Error("The active account changed before this request completed.");
    error.code = "SESSION_CHANGED";
    clearUserDataSnapshots();
    window.dispatchEvent(new CustomEvent("circlemaps:sessionchange"));
    return error;
  }

  function isSessionChangedError(error) {
    return Boolean(error && error.code === "SESSION_CHANGED");
  }

  function isAuthenticated() {
    const token = getToken();
    return Boolean(token && isTokenCurrent(token));
  }

  function initializeSessionGuard() {
    const currentPage = window.location.pathname.split("/").pop();
    const token = getToken();
    if (token && !isTokenCurrent(token)) {
      redirectToLogin();
      return;
    }

    if (currentPage === "map.html" && !isAuthenticated()) {
      redirectToLogin();
      return;
    }

    document.addEventListener("click", event => {
      const target = event.target instanceof Element ? event.target.closest('a[href]') : null;
      if (!target) return;

      const destination = new URL(target.href, window.location.href);
      if (destination.origin !== window.location.origin || destination.pathname.split("/").pop() !== "map.html") {
        return;
      }
      if (!isAuthenticated()) {
        event.preventDefault();
        redirectToLogin();
      }
    }, true);
  }

  function setNotificationBadge(hasUnread) {
    document.querySelectorAll('a[href="notifications.html"]').forEach(link => {
      let badge = link.querySelector("[data-notification-badge]");
      if (hasUnread && !badge) {
        badge = document.createElement("span");
        badge.dataset.notificationBadge = "";
        badge.className = "w-2 h-2 rounded-full bg-red-500 absolute top-2.5 right-2.5 ring-2 ring-white";
        badge.setAttribute("aria-label", "Unread notifications");
        link.appendChild(badge);
      } else if (!hasUnread && badge) {
        badge.remove();
      }
    });
  }

  async function refreshNotificationBadge() {
    if (!getToken() || !document.querySelector('a[href="notifications.html"]')) return;

    try {
      const notifications = await request("/notifications");
      setNotificationBadge(Array.isArray(notifications) && notifications.some(notification => !notification.is_read));
    } catch (error) {
      if (!isAuthRedirectError(error) && !isSessionChangedError(error)) {
        console.error("Could not load notification badge.", error);
      }
    }
  }

  async function request(path, options) {
    const requestOptions = options || {};
    const { auth: useAuth = true, ...fetchOptions } = requestOptions;
    const headers = new Headers(requestOptions.headers || {});
    const token = useAuth ? getToken() : null;

    if (token) {
      if (!isTokenCurrent(token)) {
        redirectToLogin();
        throw authRedirectError("Your session has expired. Please log in again.");
      }
      headers.set("Authorization", `Bearer ${token}`);
    }

    let body = requestOptions.body;
    if (body && typeof body !== "string" && !(body instanceof FormData)) {
      headers.set("Content-Type", "application/json");
      body = JSON.stringify(body);
    }
    headers.set("Accept", "application/json");

    const response = await fetch(`${BASE_URL}${path}`, {
      ...fetchOptions,
      headers,
      body,
    });

    if (useAuth && token !== getToken()) {
      throw sessionChangedError();
    }

    if (response.status === 401 && useAuth) {
      redirectToLogin();
      throw authRedirectError("Your session is invalid. Please log in again.");
    }

    if (response.status === 204) return null;

    const text = await response.text();
    if (useAuth && token !== getToken()) {
      throw sessionChangedError();
    }
    let data;
    try {
      data = text ? JSON.parse(text) : null;
    } catch {
      throw new Error("The server returned an invalid response.");
    }

    if (!response.ok) {
      throw new Error(data && data.error ? data.error : `Request failed (${response.status}).`);
    }
    return data;
  }

  function getAIChatHistory() {
    return request("/ai/chat/history");
  }

  function sendAIChatMessage(message) {
    return request("/ai/chat", { method: "POST", body: { message } });
  }

  function scanItem(itemName, description, imageURL, location) {
    const body = { item_name: itemName, description, image_url: imageURL };
    if (location) {
      body.lat = location.lat;
      body.lng = location.lng;
    }
    return request("/scan", {
      method: "POST",
      body,
    });
  }

  function clearAIChatHistory() {
    return request("/ai/chat/history", { method: "DELETE" });
  }

  function setSession(token, user) {
    const previousUser = readStoredUser();
    if (previousUser.id && (!user || previousUser.id !== user.id)) {
      clearUserDataSnapshots(previousUser.id);
      window.dispatchEvent(new CustomEvent("circlemaps:sessionchange"));
    }
    localStorage.setItem("token", token);
    if (user) {
      localStorage.removeItem("user");
      localStorage.removeItem("user_name");
      setCurrentUser(user);
    } else {
      localStorage.removeItem("user");
      localStorage.removeItem("user_name");
    }
  }

  window.CircleMapsAPI = {
    BASE_URL,
    ENABLE_DEMO_SIMULATION,
    request,
    getAIChatHistory,
    sendAIChatMessage,
    scanItem,
    clearAIChatHistory,
    getLanguage,
    setLanguage,
    getToken,
    getCurrentUser,
    setCurrentUser,
    setSession,
    clearSession,
    isAuthRedirectError,
    isSessionChangedError,
    setNotificationBadge,
  };

  window.addEventListener("storage", event => {
    if (event.key === "token" && event.oldValue !== event.newValue) {
      clearUserDataSnapshots();
      window.dispatchEvent(new CustomEvent("circlemaps:sessionchange"));
    }
  });

  initializeSessionGuard();

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", renderCurrentUser);
    document.addEventListener("DOMContentLoaded", initializeLanguage);
    document.addEventListener("DOMContentLoaded", refreshNotificationBadge);
  } else {
    renderCurrentUser();
    initializeLanguage();
    refreshNotificationBadge();
  }
})();
