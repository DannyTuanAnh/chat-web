const userId = localStorage.getItem("userId");
const token = localStorage.getItem("token");
console.log("User ID:", userId);
console.log("Token:", token);
if (!token || token === "undefined") {
  alert("Bạn chưa đăng nhập!");
  console.error("Token not found in localStorage");
  window.location.href = "./login.html"; // chuyển sang trang login
}
