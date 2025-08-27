<template>
  <div class="container mt-4">
    <h2 class="mb-3">Real Time User List Fetch </h2>

    <!-- Input + Button -->
    <!-- <div class="input-group mb-3">
      <input
        v-model="message"
        type="text"
        class="form-control"
        placeholder="Type a message..."
        @keyup.enter="sendMessage"
      />
      <button class="btn btn-primary" @click="sendMessage">
        Send
      </button>
    </div> -->

    <!-- Messages -->
    <ul class="list-group">
      <li
        v-for="(msg, index) in messages"
        :key="index"
        class="list-group-item"
      >
        {{ msg }}
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from "vue";

// State
const ws = ref<WebSocket | null>(null);
const message = ref<string>("");
const messages = ref<string[]>([]);

// Send message to server
const sendMessage = () => {
  if (message.value.trim() !== "" && ws.value) {
    ws.value.send(message.value);
    messages.value.push("You: " + message.value);
    message.value = "";
  }
};

// Lifecycle
onMounted(() => {
  ws.value = new WebSocket("ws://localhost:8123/ws");

  ws.value.onopen = () => {
    console.log("✅ Connected");
    messages.value.push("✅ Connected to server");
  };

  ws.value.onmessage = (event: MessageEvent) => {
    console.log("📩 Received:", event.data);
    messages.value.push("Server: " + event.data);
  };

  ws.value.onclose = () => {
    console.log("❌ Disconnected");
    messages.value.push("❌ Disconnected from server");
  };

  ws.value.onerror = (err) => {
    console.error("⚠️ WebSocket error:", err);
  };
});

onBeforeUnmount(() => {
  if (ws.value) {
    ws.value.close();
  }
});
</script>
