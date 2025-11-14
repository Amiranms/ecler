import { useState } from "react";
import styles from "./ChatContainer.module.css";
import ChatSideBar from "../ChatSideBar/ChatSideBar";
import MessageArea from "../MessageArea/MessageArea";
import InputArea from "../InputArea/InputArea";

// 0. реализовать всё в качестве одного компонента,
// 1. вынести в разные компоненты

export default function ChatContainer() {
  const [isSideBarOpened, setIsSideBarOpened] = useState(false);

  return (
    <div className={styles.chatContainer}>
      <div className={styles.mainArea}>
        <MessageArea />
        <InputArea />
      </div>
      <ChatSideBar />
    </div>
  );
}
