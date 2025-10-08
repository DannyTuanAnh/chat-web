window.reloadFriends = async function () {
  const userId = localStorage.getItem("userId");
  const token = localStorage.getItem("token");
  // Gọi API lấy danh sách bạn bè
  const res = await fetch(
    `http://${BACKEND_IP}/api/friends?user_id=${userId}`,
    {
      headers: { Authorization: token },
    }
  );
  const friends = await res.json();
  console.log("Friends:", friends);
  if (friends && friends.length) {
    const friendListTitle = document.querySelector(".friend-list-title");
    const friendListArea = document.querySelector(".friend-list-area");
    friendListTitle.textContent = `Bạn bè (${friends.length})`;
    friends.forEach((friend) => {
      const div = document.createElement("div");
      div.className = "friend-list-item";
      div.innerHTML = `
    <div class="friend-avatar">
      <i class="fa-regular fa-circle-user"></i>
    </div>
    <span class="friend-list-name">${friend.fullname}</span>
    <span class="friend-list-more"><i class="fa-solid fa-ellipsis"></i></span>
  `;
      friendListArea.appendChild(div);
    });
  } else {
    const friendListTitle = document.querySelector(".friend-list-title");
    friendListTitle.textContent = `Bạn bè (0)`;
  }
};
window.reloadFriends();
