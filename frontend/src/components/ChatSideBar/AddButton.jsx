import styles from "./ChatSideBar.module.css";

export default function AddButton({ onClick, avatarUrl }) {
  return (
    <button className={styles.addTeamChatButton} onClick={onClick}>
      <img src={avatarUrl}></img>
    </button>
  );
}
