// Đăng xuất khi bấm vào biểu tượng đăng xuất
document.getElementById("logout").addEventListener("click", function () {
  if (confirm("Bạn có chắc chắn muốn đăng xuất không?")) {
    localStorage.removeItem("token");
    localStorage.removeItem("userId");
    window.location.href = "login.html";
  }
});
