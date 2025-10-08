document
  .getElementById("login-form")
  .addEventListener("submit", async function (e) {
    e.preventDefault(); // chặn reload

    const email = document.getElementById("email_login").value;
    const password = document.getElementById("password_login").value;

    const res = await fetch(`http://${BACKEND_IP}/api/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password }),
    });

    const data = await res.json();
    if (res.ok) {
      alert("Đăng nhập thành công!");
      let token = data.token;
      if (!token) {
        alert("Không tìm thấy token trong phản hồi!");
        return;
      }
      const decoded = jwt_decode(token);
      const userId = decoded.user_id;
      console.log("User ID:", userId);
      if (!userId) {
        alert("Không tìm thấy user_id trong token!");
        return;
      }
      localStorage.setItem("token", token); // lưu token
      localStorage.setItem("userId", userId); // lưu token
      window.location.href = "index.html"; // chuyển sang trang main
    } else {
      alert("Lỗi: " + data.error);
    }
  });
