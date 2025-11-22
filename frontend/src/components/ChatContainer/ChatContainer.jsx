import { useState } from "react";
import styles from "./ChatContainer.module.css";
import ChatSideBar from "../ChatSideBar/ChatSideBar";
import MessagesArea from "../MessagesArea/MessagesArea";
import InputArea from "../InputArea/InputArea";

export default function ChatContainer() {
  // TODO: mock

  const [currentUser] = useState({
    id: 1,
    name: "Шайтан Игоревич",
    avatarSrc: "/avatar3.png",
  });

  const [messages, setMessages] = useState([
    {
      avatarSrc: "/avatar1.png",
      messageContent: `Lorem ipsum, dolor sit amet consectetur adipisicing elit. Sunt, mollitia
        sint. Amet cupiditate aliquam veritatis accusamus eum totam consectetur
        magnam officia a dignissimos, earum neque numquam obcaecati voluptas
        saepe laboriosam? Lorem ipsum, dolor sit amet consectetur adipisicing
        elit. Sunt, mollitia sint. Amet cupiditate aliquam veritatis accusamus
        eum totam consectetur magnam officia a dignissimos, earum neque numquam
        obcaecati voluptas saepe laboriosam?`,
    },
    {
      avatarSrc: "/avatar2.png",
      messageContent: `Lorem, ipsum dolor sit amet consectetur adipisicing elit. Eligendi nam
        reiciendis laudantium voluptatum! Omnis porro possimus fugit nam impedit
        inventore blanditiis veniam nulla, corporis dolor incidunt, facilis
        sapiente eaque. Dicta.`,
    },
  ]);

  const addMessage = (m) => {
    setMessages((prevMessages) => [...prevMessages, m]);
  };

  return (
    <div className={styles.chatContainer}>
      <div className={styles.mainArea}>
        <MessagesArea messages={messages} />
        <InputArea currentUser={currentUser} onSendMessage={addMessage} />
      </div>
      <ChatSideBar />
    </div>
  );
}
