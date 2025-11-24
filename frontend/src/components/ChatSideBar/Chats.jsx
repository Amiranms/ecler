import { useEffect, useState } from "react";
import styles from "./ChatSideBar.module.css";
import AddPrivateChatData from "../AddPrivateChatData/AddPrivateChatData";
import SideBarActivityModal from "../SideBarActivityModal/SideBarActivityModal";
import ChatEntry from "./ChatEntry";
import AddButton from "./AddButton";

export default function Chats() {
  // mocked yet, need counting state probably
  const [isAddChatPressed, setAddChatPressed] = useState(false);
  const openAddChatModal = () => setAddChatPressed(true);
  const closeAddChatModal = () => setAddChatPressed(false);

  return (
    <div className={styles.chatContainer}>
      <ChatEntry> #1 </ChatEntry>
      <ChatEntry> #2 </ChatEntry>
      <ChatEntry> #3 </ChatEntry>
      <AddButton onClick={openAddChatModal} avatarUrl={"/plus-add-button.png"} />
      {isAddChatPressed && (
        <SideBarActivityModal
          isOpen={isAddChatPressed}
          onClose={closeAddChatModal}
        >
          <AddPrivateChatData></AddPrivateChatData>
        </SideBarActivityModal>
      )}
    </div>
  );
}
