document
  .getElementById("signup-form")
  .addEventListener("submit", async function (e) {
    e.preventDefault(); // chặn reload

    const fullname = document.getElementById("fullname").value;
    const email = document.getElementById("email_signup").value;
    const password = document.getElementById("password_signup").value;
    const agree = document.getElementById("agree").checked;

    if (!agree) {
      alert("Bạn phải đồng ý với điều khoản!");
      return;
    }

    const res = await fetch(`http://${BACKEND_IP}/api/register`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ fullname, email, password }),
    });

    const data = await res.json();
    if (res.ok) {
      alert("Đăng ký thành công!");
      window.location.href = "./login.html"; // chuyển sang trang login
    } else {
      alert("Lỗi: " + data.error);
    }
  });
