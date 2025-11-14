import styles from "./ChatSideBar.module.css";

export default function Chats() {
  // mocked yet, need counting state probably
  return (
    <div className={styles.chatContainer}>
      <div className={styles.chatEntry}>#1</div>
      <div className={styles.chatEntry}>#2</div>
      <div className={styles.chatEntry}>#3</div>
      <button className={styles.addTeamChatButton}>
        <img src="/plus-add-button.png"></img>
      </button>
    </div>
  );
}
