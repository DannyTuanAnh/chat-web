let userToken = localStorage.getItem("token");
window.ws = new WebSocket(`ws://${BACKEND_IP}/ws?token=${userToken}`);
window.ws.onopen = function () {
  console.log("WebSocket connected!");
};
window.ws.onmessage = function (event) {
  console.log("WebSocket message received:", event.data);
  const data = JSON.parse(event.data);
  if (data.type === "friend_request_received" && window.reloadInvites) {
    window.reloadInvites();
  }
  if (data.type === "friend_accepted" && window.reloadFriends) {
    window.reloadFriends();
    window.reloadFriendsChat();
  }
  if (data.type === "chat_message") {
    // Hiển thị tin nhắn mới nếu đang mở đúng phòng chat
    const chatMessagesDiv = document.querySelector(".chat-messages");
    // Kiểm tra đang chat với đúng người gửi/nhận
    const chatHeader = document.querySelector(".chat-header span");
    const chatArea = document.querySelector(".chat-area");
    const currentFriendId = chatArea ? chatArea.dataset.friendId : null;
    if (
      (chatMessagesDiv &&
        chatHeader &&
        data.sender_id == localStorage.getItem("userId") &&
        data.receiver_id == currentFriendId) ||
      (data.sender_id == currentFriendId &&
        data.receiver_id == localStorage.getItem("userId"))
    ) {
      const msgRow = document.createElement("div");
      const isMe = data.sender_id == localStorage.getItem("userId");
      msgRow.className = isMe ? "message-row me" : "message-row";
      msgRow.innerHTML = `
        <div style="display: flex; align-items: flex-end; gap: 8px">
          ${
            !isMe
              ? '<div class="friend-avatar"><i class="fa-regular fa-circle-user"></i></div>'
              : ""
          }
          <div>
            <div class="message">${data.content}</div>
            <span class="message-time">${
              data.created_at ? data.created_at.slice(11, 16) : ""
            }</span>
          </div>
        </div>
      `;
      chatMessagesDiv.appendChild(msgRow);
      chatMessagesDiv.scrollTop = chatMessagesDiv.scrollHeight;
    }
    // Realtime cập nhật friend-last
    const friendItems = document.querySelectorAll(".friend-item");
    friendItems.forEach((item) => {
      // Giả sử bạn lưu user_id vào data-friend-id khi tạo friendDiv
      const friendId = item.dataset.friendId;
      if (friendId == data.sender_id || friendId == data.receiver_id) {
        const lastDiv = item.querySelector(".friend-last");
        if (lastDiv) lastDiv.textContent = data.content;
      }
    });
  }
};
