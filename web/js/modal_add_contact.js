document.getElementById("add-contact").onclick = async function () {
  document.getElementById("modal-add-friend").style.display = "flex";
  const modalList = document.querySelector(".modal-list");

  // Gọi API lấy danh sách người dùng
  try {
    const token = localStorage.getItem("token");
    const userId = localStorage.getItem("userId");
    console.log("User ID:", userId);
    if (!token) {
      alert("Bạn chưa đăng nhập!");
      window.location.href = "/chatwebsocket/web/login.html"; // chuyển sang trang login
      return;
    }
    const res = await fetch("http://localhost:8080/api/usersContact", {
      headers: {
        Authorization: token,
      },
    });

    const users = await res.json();

    if (!Array.isArray(users)) {
      modalList.innerHTML = "<div>Lỗi dữ liệu!</div>";
      return;
    }

    // Render danh sách, loại bỏ trường hợp user_id hiện tại bằng friend_id và status là pending
    modalList.innerHTML = users
      .filter(
        (user) =>
          !(user.friend_id === Number(userId) && user.status === "pending")
      )
      .map(
        (user) => `
      <div class="modal-item">
        <div class="modal-avatar"><i class="fa-regular fa-circle-user"></i></div>
        <span class="modal-name">${user.fullname}</span>
        <button class="modal-add-btn" id = "add-contact" data-userid="${user.user_id}">Kết bạn</button>
      </div>
    `
      )
      .join("");
    //Nếu status là pending thì thay nội dung nút thành "Đã gửi yêu cầu" và vô hiệu hóa nút
    modalList.querySelectorAll(".modal-add-btn").forEach((btn) => {
      const friendId = btn.getAttribute("data-userid");
      const userObj = users.find((u) => u.user_id === Number(friendId));
      if (userObj && userObj.status === "pending") {
        btn.textContent = "Đã gửi yêu cầu";
        btn.disabled = true;
      }
    });
  } catch (e) {
    modalList.innerHTML = "<div>Lỗi tải danh sách!</div>";
    console.error("Error fetching users:", e);
  }
};

// Đóng modal khi bấm vào nút X
document.getElementById("close-modal").onclick = function () {
  document.getElementById("modal-add-friend").style.display = "none";
};
// Đóng modal khi click ra ngoài
document.getElementById("modal-add-friend").onclick = function (e) {
  if (e.target === this) this.style.display = "none";
};
