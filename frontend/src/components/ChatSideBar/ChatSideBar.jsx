import styles from "./ChatSideBar.module.css";

export default function ChatSideBar() {
  return (
    <div className={styles.sideBar}>
      <button className={styles.sideBarButton}>
        <img src="/teams.png"></img>
      </button>
      <button className={styles.sideBarButton}>
        <img src="/chats.png"></img>
      </button>
    </div>
  );
}
