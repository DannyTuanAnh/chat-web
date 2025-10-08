-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Máy chủ: 127.0.0.1
-- Thời gian đã tạo: Th8 25, 2025 lúc 05:08 PM
-- Phiên bản máy phục vụ: 10.4.32-MariaDB
-- Phiên bản PHP: 8.0.30

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Cơ sở dữ liệu: `websocket_pyctalk`
--

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `friends`
--

CREATE TABLE `friends` (
  `id` int(11) NOT NULL,
  `user_id` int(11) NOT NULL,
  `friend_id` int(11) NOT NULL,
  `status` enum('pending','accepted','blocked') DEFAULT 'pending',
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Đang đổ dữ liệu cho bảng `friends`
--

INSERT INTO `friends` (`id`, `user_id`, `friend_id`, `status`, `created_at`) VALUES
(64, 3, 4, 'accepted', '2025-08-24 10:16:10'),
(65, 3, 5, 'accepted', '2025-08-24 16:58:57');

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `groups`
--

CREATE TABLE `groups` (
  `group_id` int(11) NOT NULL,
  `name` varchar(100) NOT NULL,
  `owner_id` int(11) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `group_members`
--

CREATE TABLE `group_members` (
  `group_member_id` int(11) NOT NULL,
  `group_id` int(11) NOT NULL,
  `user_id` int(11) NOT NULL,
  `role` enum('member','admin') DEFAULT 'member',
  `joined_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `group_messages`
--

CREATE TABLE `group_messages` (
  `group_message_id` int(11) NOT NULL,
  `group_id` int(11) NOT NULL,
  `sender_id` int(11) NOT NULL,
  `content` text NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `private_messages`
--

CREATE TABLE `private_messages` (
  `private_message_id` int(11) NOT NULL,
  `sender_id` int(11) NOT NULL,
  `receiver_id` int(11) NOT NULL,
  `content` text NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Đang đổ dữ liệu cho bảng `private_messages`
--

INSERT INTO `private_messages` (`private_message_id`, `sender_id`, `receiver_id`, `content`, `created_at`) VALUES
(1, 3, 4, 'Hello', '2025-08-24 15:43:05'),
(2, 3, 4, 'hi', '2025-08-24 17:14:11'),
(3, 3, 4, 'hihi', '2025-08-24 17:16:00'),
(4, 4, 3, 'ok', '2025-08-24 17:21:03'),
(5, 3, 4, 'ok', '2025-08-24 17:22:23'),
(6, 4, 3, 'chưa kết nối', '2025-08-24 17:22:38'),
(7, 3, 4, 'kì vậy', '2025-08-24 17:27:08'),
(8, 3, 4, 'hi', '2025-08-24 17:40:59'),
(9, 3, 4, 'oke rồi nè', '2025-08-24 17:41:04'),
(10, 3, 4, 'yeahhhh', '2025-08-24 17:41:14'),
(11, 3, 4, 'ok', '2025-08-24 17:42:27'),
(12, 3, 4, 'ồ', '2025-08-24 17:42:41'),
(13, 4, 3, 'vậy sao', '2025-08-24 17:43:00'),
(14, 3, 4, 'ồ', '2025-08-24 17:48:02'),
(15, 4, 3, 'haha', '2025-08-24 17:48:14'),
(16, 4, 3, 'há há', '2025-08-24 17:48:24'),
(17, 3, 4, 'ooooooooooooooooooooooooooooo', '2025-08-24 17:57:34'),
(18, 3, 4, 'vậy sao', '2025-08-24 17:57:41'),
(19, 3, 4, 'oke', '2025-08-24 17:57:44'),
(20, 4, 3, 'oke', '2025-08-24 18:00:05'),
(21, 4, 3, 'ồ', '2025-08-24 18:00:20'),
(22, 3, 4, 'i', '2025-08-24 18:00:47'),
(23, 3, 4, 'ok', '2025-08-24 18:02:02'),
(24, 3, 4, 'ồ', '2025-08-24 18:02:07'),
(25, 3, 4, 'thấy không', '2025-08-24 18:02:18'),
(26, 3, 4, 'mất avatar rồi', '2025-08-24 18:02:28'),
(27, 3, 4, 'chào buổi sáng', '2025-08-25 04:23:45'),
(28, 3, 4, 'hi', '2025-08-25 07:13:17'),
(29, 3, 4, 'ok', '2025-08-25 07:13:38'),
(30, 4, 3, 'ok', '2025-08-25 07:13:42'),
(31, 3, 4, 'ồ', '2025-08-25 07:15:26'),
(32, 3, 4, 'hi', '2025-08-25 07:42:49'),
(33, 4, 3, 'thấy chưa', '2025-08-25 07:43:40'),
(34, 4, 3, 'ồ', '2025-08-25 07:43:42'),
(35, 3, 4, 'oke rồi á', '2025-08-25 07:43:46'),
(36, 3, 4, 'lô đạt', '2025-08-25 08:22:18'),
(37, 3, 4, 'sao', '2025-08-25 08:22:37'),
(38, 4, 3, 'ok', '2025-08-25 08:22:40');

-- --------------------------------------------------------

--
-- Cấu trúc bảng cho bảng `users`
--

CREATE TABLE `users` (
  `user_id` int(11) NOT NULL,
  `name` varchar(50) NOT NULL,
  `email` varchar(100) NOT NULL,
  `password` varchar(255) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Đang đổ dữ liệu cho bảng `users`
--

INSERT INTO `users` (`user_id`, `name`, `email`, `password`, `created_at`) VALUES
(3, 'Trần Tuấn Anh', 'anh@gmail.com', '$2a$10$S3L1PEFnnd4q6EqyjH10reM4O7eXb/wPeYzP2NVAc7nwjiAa/chNO', '2025-08-21 05:27:15'),
(4, 'Hồ Tấn Đạt', 'dat@gmail.com', '$2a$10$Oi6GM/JScCrItdPAXQq5H.hwIyBFV.0RWHvmym8b7kajCJxoaPXL.', '2025-08-21 11:19:59'),
(5, 'Trần Hải Đăng', 'dang@gmail.com', '$2a$10$22BoASGLvfBO7GX/C4.ezObiVROffDROjGabkAiL/a6/4bcjlHVAK', '2025-08-21 11:21:04'),
(6, 'Trần Hoàng Phương', 'phuong@gmail.com', '$2a$10$uV5TCCLyayrQFrjdmxKB6uKDWwxFbD.sg/UGr8U3cMdudksxRAojK', '2025-08-21 11:34:03'),
(7, 'Phạm Trần Yến Ninh', 'ninh@gmail.com', '$2a$10$9g9VqNQ2JgHjMuOWhKxha.B/ynPRuIGV8HbJf.GT9f4aPahTVCz1i', '2025-08-21 11:34:36'),
(8, 'Phương Thị Tuyết Nhung', 'nhung@gmail.com', '$2a$10$CHajJf1Pq70HUvVaNQ.xmO4KipVZAP1Zr7LbTXfcysV62MWMN7h62', '2025-08-21 11:35:40');

--
-- Chỉ mục cho các bảng đã đổ
--

--
-- Chỉ mục cho bảng `friends`
--
ALTER TABLE `friends`
  ADD PRIMARY KEY (`id`),
  ADD KEY `user_id` (`user_id`),
  ADD KEY `friend_id` (`friend_id`);

--
-- Chỉ mục cho bảng `groups`
--
ALTER TABLE `groups`
  ADD PRIMARY KEY (`group_id`),
  ADD KEY `owner_id` (`owner_id`);

--
-- Chỉ mục cho bảng `group_members`
--
ALTER TABLE `group_members`
  ADD PRIMARY KEY (`group_member_id`),
  ADD KEY `group_id` (`group_id`),
  ADD KEY `user_id` (`user_id`);

--
-- Chỉ mục cho bảng `group_messages`
--
ALTER TABLE `group_messages`
  ADD PRIMARY KEY (`group_message_id`),
  ADD KEY `group_id` (`group_id`),
  ADD KEY `sender_id` (`sender_id`);

--
-- Chỉ mục cho bảng `private_messages`
--
ALTER TABLE `private_messages`
  ADD PRIMARY KEY (`private_message_id`),
  ADD KEY `sender_id` (`sender_id`),
  ADD KEY `receiver_id` (`receiver_id`);

--
-- Chỉ mục cho bảng `users`
--
ALTER TABLE `users`
  ADD PRIMARY KEY (`user_id`),
  ADD UNIQUE KEY `Email` (`email`);

--
-- AUTO_INCREMENT cho các bảng đã đổ
--

--
-- AUTO_INCREMENT cho bảng `friends`
--
ALTER TABLE `friends`
  MODIFY `id` int(11) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=66;

--
-- AUTO_INCREMENT cho bảng `groups`
--
ALTER TABLE `groups`
  MODIFY `group_id` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT cho bảng `group_members`
--
ALTER TABLE `group_members`
  MODIFY `group_member_id` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT cho bảng `group_messages`
--
ALTER TABLE `group_messages`
  MODIFY `group_message_id` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT cho bảng `private_messages`
--
ALTER TABLE `private_messages`
  MODIFY `private_message_id` int(11) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=39;

--
-- AUTO_INCREMENT cho bảng `users`
--
ALTER TABLE `users`
  MODIFY `user_id` int(11) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=9;

--
-- Các ràng buộc cho các bảng đã đổ
--

--
-- Các ràng buộc cho bảng `friends`
--
ALTER TABLE `friends`
  ADD CONSTRAINT `friends_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `users` (`user_id`),
  ADD CONSTRAINT `friends_ibfk_2` FOREIGN KEY (`friend_id`) REFERENCES `users` (`user_id`);

--
-- Các ràng buộc cho bảng `groups`
--
ALTER TABLE `groups`
  ADD CONSTRAINT `groups_ibfk_1` FOREIGN KEY (`owner_id`) REFERENCES `users` (`user_id`);

--
-- Các ràng buộc cho bảng `group_members`
--
ALTER TABLE `group_members`
  ADD CONSTRAINT `group_members_ibfk_1` FOREIGN KEY (`group_id`) REFERENCES `groups` (`group_id`),
  ADD CONSTRAINT `group_members_ibfk_2` FOREIGN KEY (`user_id`) REFERENCES `users` (`user_id`);

--
-- Các ràng buộc cho bảng `group_messages`
--
ALTER TABLE `group_messages`
  ADD CONSTRAINT `group_messages_ibfk_1` FOREIGN KEY (`group_id`) REFERENCES `groups` (`group_id`),
  ADD CONSTRAINT `group_messages_ibfk_2` FOREIGN KEY (`sender_id`) REFERENCES `users` (`user_id`);

--
-- Các ràng buộc cho bảng `private_messages`
--
ALTER TABLE `private_messages`
  ADD CONSTRAINT `private_messages_ibfk_1` FOREIGN KEY (`sender_id`) REFERENCES `users` (`user_id`),
  ADD CONSTRAINT `private_messages_ibfk_2` FOREIGN KEY (`receiver_id`) REFERENCES `users` (`user_id`);
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
