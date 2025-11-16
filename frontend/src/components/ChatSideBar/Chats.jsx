import { useEffect, useState } from "react";
import styles from "./ChatSideBar.module.css";
import AddPrivateChatData from "../AddPrivateChatData/AddPrivateChatData";
import SideBarActivityModal from "../SideBarActivityModal/SideBarActivityModal";

export default function Chats() {
  // mocked yet, need counting state probably
  const [isAddChatPressed, setAddChatPressed] = useState(false);
  const openAddChatModal = () => setAddChatPressed(true);
  const closeAddChatModal = () => setAddChatPressed(false);

  return (
    <div className={styles.chatContainer}>
      <div className={styles.chatEntry}>#1</div>
      <div className={styles.chatEntry}>#2</div>
      <div className={styles.chatEntry}>#3</div>
      <button className={styles.addTeamChatButton} onClick={openAddChatModal}>
        <img src="/plus-add-button.png"></img>
      </button>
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
