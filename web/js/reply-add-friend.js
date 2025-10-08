document.addEventListener("DOMContentLoaded", async function () {
  const userId = localStorage.getItem("userId");
  const token = localStorage.getItem("token");
  console.log();
  console.log("User ID:", userId);

  // Hàm reload danh sách lời mời đã nhận
  window.reloadInvites = async function () {
    const res = await fetch(
      `http://${BACKEND_IP}/api/received-invites?user_id=${userId}`,
      {
        headers: { Authorization: token },
      }
    );
    const inviteTitle = document.querySelector(".invite-title");
    const inviteList = document.querySelector(".invite-list");
    if (!inviteTitle || !inviteList) {
      // Nếu không tìm thấy, có thể tạo lại phần tử hoặc báo lỗi
      return;
    }

    const invites = await res.json();
    console.log(invites);
    if (invites && invites.length > 0) {
      inviteTitle.textContent = `Lời mời đã nhận (${invites.length})`;
      inviteList.innerHTML = "";
      invites.forEach((invite) => {
        const div = document.createElement("div");
        div.className = "invite-item";
        div.setAttribute("data-inviteid", invite.id);
        div.setAttribute("data-senderid", invite.user_id);
        div.innerHTML = `
      <div class="friend-avatar"><i class="fa-regular fa-circle-user"></i></div>
              <span class="invite-name">${invite.sender_name}</span>
              <button class="invite-btn decline">Từ chối</button>
              <button class="invite-btn accept">Đồng ý</button>
    `;
        inviteList.appendChild(div);
      });
      // Gắn lại sự kiện cho nút Đồng ý và Từ chối
      inviteList.querySelectorAll(".invite-item").forEach((item) => {
        const inviteId = item.getAttribute("data-inviteid");
        const senderId = item.getAttribute("data-senderid");
        const acceptBtn = item.querySelector(".accept");
        const declineBtn = item.querySelector(".decline");
        acceptBtn.onclick = async function () {
          try {
            const res = await fetch(`http://${BACKEND_IP}/api/acpFriends`, {
              method: "POST",
              headers: {
                "Content-Type": "application/json",
                Authorization: token,
              },
              body: JSON.stringify({
                id: Number(inviteId),
                user_id: Number(senderId),
                friend_id: Number(userId),
                status: "accepted",
              }),
            });
            if (res.ok) {
              item.remove();
              //tải lại danh sách lời mời
              await window.reloadInvites();
            } else {
              alert("Lỗi xác nhận kết bạn!");
              console.log("Error response:", res.status, res.statusText);
              console.log("Error details:", await res.text());
            }
          } catch (e) {
            alert("Lỗi mạng!");
            console.error("Lỗi khi xác nhận kết bạn:", e);
          }
        };

        declineBtn.onclick = async function () {
          try {
            const res = await fetch(`http://${BACKEND_IP}/api/delete-invite`, {
              method: "POST",
              headers: {
                "Content-Type": "application/json",
                Authorization: token,
              },
              body: JSON.stringify({
                invite_id: Number(inviteId),
              }),
            });
            if (res.ok) {
              item.remove();
              //tải lại danh sách lời mời
              await window.reloadInvites();
            } else {
              alert("Lỗi từ chối lời mời!");
            }
          } catch (e) {
            alert("Lỗi mạng!");
          }
        };
      });
    } else {
      inviteTitle.textContent = "Lời mời đã nhận (0)";
    }
  };
  await window.reloadInvites();
});
