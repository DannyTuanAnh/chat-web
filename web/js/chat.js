async function reloadFriendsAndChats() {
  const userId = localStorage.getItem("userId");
  const token = localStorage.getItem("token");
  // Lấy danh sách bạn bè
  const res = await fetch(
    `http://${BACKEND_IP}/api/friends?user_id=${userId}`,
    {
      headers: { Authorization: token },
    }
  );
  const friends = await res.json();
  console.log("Friends:", friends);
  const friendListArea = document.querySelector(".friend-list-items");
  friendListArea.innerHTML = "";
  if (friends && friends.length) {
    friends.forEach(async (friend) => {
      // Tạo friend-item
      const friendDiv = document.createElement("div");
      friendDiv.className = "friend-item";
      friendDiv.setAttribute("data-friend-id", friend.user_id);
      friendDiv.innerHTML = `
            <div class="friend-avatar">
              <i class="fa-regular fa-circle-user"></i>
            </div>
            <div class="friend-info">
              <div class="friend-name">${friend.fullname}</div>
              <div class="friend-last">Đang tải tin nhắn...</div>
            </div>
          `;
      friendListArea.appendChild(friendDiv);
      // Lấy đoạn chat cuối cùng với bạn này
      try {
        const chatRes = await fetch(
          `http://${BACKEND_IP}/api/chat/last?user_id=${userId}&friend_id=${friend.user_id}`,
          {
            headers: { Authorization: token },
          }
        );
        const chat = await chatRes.json();
        const lastMsg =
          chat && chat.message ? chat.message : "Chưa có tin nhắn";
        friendDiv.querySelector(".friend-last").textContent = lastMsg;
      } catch (err) {
        friendDiv.querySelector(".friend-last").textContent =
          "Không lấy được tin nhắn";
      }
      // Thêm sự kiện click để hiển thị không gian chat với bạn này
      friendDiv.addEventListener("click", async function () {
        // Render lại toàn bộ chat-area khi click bạn bè
        const chatArea = document.querySelector(".chat-area");
        //set data cho chatArea
        chatArea.dataset.friendId = friend.user_id;
        chatArea.innerHTML = `
              <div class="chat-header">
                <span>${friend.fullname}</span>
                <div class="chat-icons">
                  <i class="fa-solid fa-phone"></i>
                  <i class="fa-solid fa-video"></i>
                  <i class="fa-solid fa-people-group"></i>
                </div>
              </div>
              <div class="chat-messages"></div>
              <form class="chat-input">
                <input type="text" placeholder="Nhập tin nhắn..." />
                <button type="submit" class="send-btn"  data-friend-id="${friend.user_id}">&#10148;</button>
              </form>
            `;
        // Lấy đoạn chat với bạn này
        try {
          const chatRes = await fetch(
            `http://${BACKEND_IP}/api/chat?user_id=${userId}&friend_id=${friend.user_id}`,
            {
              headers: { Authorization: token },
            }
          );
          const chatList = await chatRes.json();
          const chatMessagesDiv = chatArea.querySelector(".chat-messages");
          chatMessagesDiv.innerHTML = "";
          chatList.forEach((msg) => {
            const msgRow = document.createElement("div");
            const isMe = msg.sender_id == userId;
            msgRow.className = isMe ? "message-row me" : "message-row";
            msgRow.innerHTML = `
                  <div style="display: flex; align-items: flex-end; gap: 8px">
                    ${
                      !isMe
                        ? '<div class="friend-avatar"><i class="fa-regular fa-circle-user"></i></div>'
                        : ""
                    }
                    <div>
                      <div class="message">${msg.content}</div>
                      <span class="message-time">${
                        msg.created_at ? msg.created_at.slice(11, 16) : ""
                      }</span>
                    </div>
                  </div>
                `;
            chatMessagesDiv.appendChild(msgRow);
          });
        } catch (err) {
          console.log("Lỗi lấy chat:", err);
        }
        // Thêm sự kiện gửi tin nhắn
        const chatForm = chatArea.querySelector(".chat-input");
        chatForm.addEventListener("submit", function (e) {
          e.preventDefault();
          const input = chatForm.querySelector("input");
          const message = input.value.trim();

          if (!message) return;
          // Gửi tin nhắn qua WebSocket
          if (window.ws && window.ws.readyState === WebSocket.OPEN) {
            window.ws.send(
              JSON.stringify({
                type: "chat_message",
                sender_id: userId,
                receiver_id: friend.user_id,
                content: message,
              })
            );
            console.log("Tin nhắn đã gửi");
            console.log(
              "Gửi tin nhắn:",
              message,
              "từ",
              userId,
              "đến bạn:",
              friend.user_id
            );
            input.value = "";
          } else {
            console.error("WebSocket chưa kết nối!");
          }
        });
      });
    });
  } else {
    friendListArea.innerHTML =
      '<div style="padding:16px">Không có bạn bè nào</div>';
  }
  // Hiển thị đoạn chat trong chat-area (ví dụ lấy với bạn đầu tiên)
  if (friends && friends.length) {
    try {
      const chatRes = await fetch(
        `http://${BACKEND_IP}/api/chat?user_id=${userId}&friend_id=${friends[0].id}`,
        {
          headers: { Authorization: token },
        }
      );
      const chatList = await chatRes.json();
      // Hiển thị chat-header khi có bạn bè đầu tiên
      const chatHeader = document.querySelector(".chat-header");
      chatHeader.style.display = "flex";
      chatHeader.querySelector("span").textContent = friends[0].fullname;
      const chatMessagesDiv = document.querySelector(".chat-messages");
      chatMessagesDiv.innerHTML = "";
      chatList.forEach((msg) => {
        const msgRow = document.createElement("div");
        msgRow.className =
          msg.sender_id == userId ? "message-row me" : "message-row";
        msgRow.innerHTML = `
              <div style="display: flex; align-items: flex-end; gap: 8px">
                <div class="friend-avatar"><i class="fa-regular fa-circle-user"></i></div>
                <div>
                  <div class="message">${msg.content}</div>
                  <span class="message-time">${msg.created_at || ""}</span>
                </div>
              </div>
            `;
        chatMessagesDiv.appendChild(msgRow);
      });
    } catch (err) {
      document.querySelector(".chat-hello").innerHTML = `<div
          style="
            padding: 32px;
            text-align: center;
            color: #224272;
            font-size: 1.3rem;
          "
        >
          Chào mừng bạn đến với Pyctalk
        </div>`;
    }
  }
}
reloadFriendsAndChats();
