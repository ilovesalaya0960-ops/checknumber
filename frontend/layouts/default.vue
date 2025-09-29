<template>
  <div class="min-h-screen bg-gray-50">
    <nav class="bg-white shadow-lg">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <NuxtLink to="/" class="text-xl font-bold text-gray-900">
              📱 ระบบจัดการเบอร์มือถือ
            </NuxtLink>
          </div>
          <div class="flex items-center space-x-4">
            <NuxtLink
              to="/dashboard"
              class="text-gray-700 hover:text-blue-600 px-3 py-2 rounded-md text-sm font-medium"
            >
              แดชบอร์ด
            </NuxtLink>
            <NuxtLink
              to="/manage"
              class="text-gray-700 hover:text-blue-600 px-3 py-2 rounded-md text-sm font-medium"
            >
              จัดการเบอร์
            </NuxtLink>
            <NuxtLink
              to="/analytics"
              class="text-gray-700 hover:text-blue-600 px-3 py-2 rounded-md text-sm font-medium"
            >
              วิเคราะห์ข้อมูล
            </NuxtLink>
            <NuxtLink
              to="/settings"
              class="text-gray-700 hover:text-blue-600 px-3 py-2 rounded-md text-sm font-medium"
            >
              ตั้งค่า
            </NuxtLink>
            <!-- Dropdown for legacy pages -->
            <div class="relative">
              <button
                @click="showLegacyMenu = !showLegacyMenu"
                class="text-gray-700 hover:text-blue-600 px-3 py-2 rounded-md text-sm font-medium flex items-center"
              >
                เครื่องมือ
                <svg class="w-4 h-4 ml-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
                </svg>
              </button>
              <div
                v-if="showLegacyMenu"
                class="absolute right-0 mt-2 w-48 bg-white rounded-md shadow-lg z-50 border border-gray-200"
              >
                <NuxtLink
                  to="/add"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-blue-50 hover:text-blue-600"
                  @click="showLegacyMenu = false"
                >
                  เพิ่มเบอร์ใหม่
                </NuxtLink>
                <NuxtLink
                  to="/expiring"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-blue-50 hover:text-blue-600"
                  @click="showLegacyMenu = false"
                >
                  ใกล้หมดอายุ
                </NuxtLink>
                <NuxtLink
                  to="/export"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-blue-50 hover:text-blue-600"
                  @click="showLegacyMenu = false"
                >
                  Export ข้อมูล
                </NuxtLink>
                <NuxtLink
                  to="/"
                  class="block px-4 py-2 text-sm text-gray-700 hover:bg-blue-50 hover:text-blue-600"
                  @click="showLegacyMenu = false"
                >
                  รายการทั้งหมด
                </NuxtLink>
              </div>
            </div>
          </div>
        </div>
      </div>
    </nav>

    <main class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <slot />
    </main>
  </div>
</template>

<script setup>
const showLegacyMenu = ref(false)

// Close dropdown when clicking outside
onMounted(() => {
  document.addEventListener('click', (e) => {
    if (!e.target.closest('.relative')) {
      showLegacyMenu.value = false
    }
  })
})
</script>