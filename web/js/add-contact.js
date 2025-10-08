// Xử lý logic khi bấm nút Kết bạn
document.addEventListener("click", async function (e) {
  if (e.target.classList.contains("modal-add-btn")) {
    const friendId = e.target.getAttribute("data-userid");
    // Lấy user_id từ token bằng jwt-decode
    const userId = localStorage.getItem("userId");
    console.log("User ID:", userId);
    if (!userId) {
      alert("Không tìm thấy user_id!");
      return;
    }
    // Gửi request tạo kết bạn
    // Gửi lời mời kết bạn qua WebSocket
    window.ws.send(
      JSON.stringify({
        type: "friend_request",
        to: Number(friendId),
      })
    );
    e.target.textContent = "Đã gửi yêu cầu";
    e.target.disabled = true;
  }
});
