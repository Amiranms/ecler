import styles from "./ChatSideBar.module.css";

export default function TeamMember({ avatarSrc }) {
  return (
    <div className={styles.teamMember}>
      <img src={avatarSrc} />
      {/*  TODO : add a name 
      <p> name </p> */}
    </div>
  );
}
